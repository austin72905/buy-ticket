package main

import (
	"log/slog"
	"os"

	"buy-ticket/internal/bootstrap"
	"buy-ticket/svc-bg-schedule/conf"
	"buy-ticket/svc-bg-schedule/controller"
	"buy-ticket/svc-bg-schedule/service"

	infraapp "github.com/austin72905/go-infra/app"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	logger := slog.With("service", "svc-bg-schedule")

	cfg, err := conf.ConfigBuilder()
	if err != nil {
		logger.Error("load configuration failed", "error", err)
		os.Exit(1)
	}
	logger.Info("config loaded", "env", cfg.App.Env, "source", cfg.ConfigSourceLoaded, "redis_addr", cfg.Redis.Addr)

	app := &infraapp.App{}
	app.SetupRuntime()
	runtime := app.Runtime

	runtime.Lifecycle.Startup.Serve = nil
	pool := bootstrap.Postgres(runtime, cfg.Postgres)
	tickets := bootstrap.Booking(runtime, cfg.BookingConfig, pool)
	payments := bootstrap.Payment(cfg.Payment, pool)
	jobs := service.NewOperations(tickets, payments)
	if err := controller.Configure(runtime, cfg.Jobs, jobs); err != nil {
		logger.Error("configure scheduler failed", "error", err)
		os.Exit(1)
	}

	logger.Info("service configured")
	app.Start()
}
