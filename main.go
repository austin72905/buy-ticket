package main

import (
	"log/slog"
	"os"

	adminconf "buy-ticket/api-bgmanage/conf"
	admin "buy-ticket/api-bgmanage/controller"
	bookingconf "buy-ticket/api-booking/conf"
	booking "buy-ticket/api-booking/controller"
	"buy-ticket/internal/bootstrap"
	"buy-ticket/internal/conf"
	"buy-ticket/internal/httpapi"
	scheduleconf "buy-ticket/svc-bg-schedule/conf"
	scheduler "buy-ticket/svc-bg-schedule/controller"
	jobs "buy-ticket/svc-bg-schedule/service"

	infraapp "github.com/austin72905/go-infra/app"
)

// @title buy-ticket API
// @version 1.0
// @description 搶票系統 API
// @BasePath /
func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	logger := slog.With("service", "buy-ticket")

	cfg, err := conf.ConfigBuilder()
	if err != nil {
		logger.Error("load configuration failed", "error", err)
		os.Exit(1)
	}
	logger.Info("config loaded", "env", cfg.App.Env, "source", cfg.ConfigSourceLoaded, "redis_addr", cfg.Redis.Addr)

	app := &infraapp.App{}
	app.SetupRuntime()
	if err := configure(app.Runtime, cfg); err != nil {
		logger.Error("configure application failed", "error", err)
		os.Exit(1)
	}

	logger.Info("service configured")
	app.Start()
}

func configure(runtime *infraapp.Runtime, cfg conf.Config) error {
	if cfg.App.Role == "scheduler" {
		runtime.Lifecycle.Startup.Serve = nil
	}

	pool := bootstrap.Postgres(runtime, cfg.Postgres)
	tickets := bootstrap.Booking(runtime, cfg.BookingConfig, pool)
	payments := bootstrap.Payment(cfg.Payment, pool)
	if cfg.App.Role == "all" || cfg.App.Role == "scheduler" {
		jobConfig := scheduleconf.JobSettings(cfg.Order, cfg.Payment.Reconcile, cfg.Outbox.Publish)
		if err := scheduler.Configure(runtime, jobConfig, jobs.NewOperations(tickets, payments)); err != nil {
			return err
		}
	}
	if cfg.App.Role == "scheduler" {
		return nil
	}

	httpConfig := bookingconf.HTTPSettings(cfg.App, cfg.Session, cfg.Queue)
	router := runtime.Web.Router()
	if err := httpapi.RegisterCommonRoutes(router, httpConfig.PprofEnabled, httpapi.AllSwagger); err != nil {
		return err
	}
	sessions := bootstrap.Sessions(runtime, cfg.Redis)
	booking.Register(router, httpConfig, pool, tickets, payments, sessions)
	admin.Register(router, adminconf.HTTPSettings(cfg.App, cfg.Session), pool, sessions, tickets.EventCache)
	runtime.Web.Listen(httpConfig.Addr)
	slog.Info("server configured", "addr", httpConfig.Addr)
	return nil
}
