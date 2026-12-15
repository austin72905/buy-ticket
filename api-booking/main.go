package main

import (
	"log/slog"
	"os"

	"buy-ticket/api-booking/conf"
	"buy-ticket/api-booking/controller"
	"buy-ticket/internal/bootstrap"
	"buy-ticket/internal/httpapi"

	infraapp "github.com/austin72905/go-infra/app"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	logger := slog.With("service", "api-booking")

	//讀取配置檔案
	cfg, err := conf.ConfigBuilder()
	if err != nil {
		logger.Error("load configuration failed", "error", err)
		os.Exit(1)
	}
	logger.Info("config loaded", "env", cfg.App.Env, "source", cfg.ConfigSourceLoaded, "redis_addr", cfg.Redis.Addr)

	app := &infraapp.App{}
	app.SetupRuntime()
	runtime := app.Runtime

	pool := bootstrap.Postgres(runtime, cfg.Postgres)
	tickets := bootstrap.Booking(runtime, cfg.BookingConfig, pool)
	payments := bootstrap.Payment(cfg.Payment, pool)
	sessions := bootstrap.Sessions(runtime, cfg.Redis)
	router := runtime.Web.Router()
	if err := httpapi.RegisterCommonRoutes(router, cfg.HTTP.PprofEnabled, httpapi.BookingSwagger); err != nil {
		logger.Error("register routes failed", "error", err)
		os.Exit(1)
	}
	controller.Register(router, cfg.HTTP, pool, tickets, payments, sessions)

	runtime.Web.Listen(cfg.HTTP.Addr)
	logger.Info("server configured", "addr", cfg.HTTP.Addr)

	logger.Info("service configured")
	app.Start()
}
