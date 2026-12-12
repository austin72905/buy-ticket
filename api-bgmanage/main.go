package main

import (
	"log/slog"
	"os"

	"buy-ticket/api-bgmanage/conf"
	"buy-ticket/api-bgmanage/controller"
	"buy-ticket/internal/bootstrap"
	"buy-ticket/internal/httpapi"

	infraapp "github.com/austin72905/go-infra/app"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	logger := slog.With("service", "api-bgmanage")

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
	sessions := bootstrap.Sessions(runtime, cfg.Redis)
	router := runtime.Web.Router()
	if err := httpapi.RegisterCommonRoutes(router, cfg.HTTP.PprofEnabled, httpapi.AdminSwagger); err != nil {
		logger.Error("register routes failed", "error", err)
		os.Exit(1)
	}
	controller.Register(router, cfg.HTTP, pool, sessions, bootstrap.EventCache(runtime, cfg.Redis))

	runtime.Web.Listen(cfg.HTTP.Addr)
	logger.Info("server configured", "addr", cfg.HTTP.Addr)

	logger.Info("service configured")
	app.Start()
}
