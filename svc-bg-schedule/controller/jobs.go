package controller

import (
	"context"
	"fmt"
	"time"

	bookingcore "buy-ticket/internal/booking"
	"buy-ticket/log"
	"buy-ticket/svc-bg-schedule/conf"
	"buy-ticket/svc-bg-schedule/domain"
	jobs "buy-ticket/svc-bg-schedule/service"

	infraapp "github.com/austin72905/go-infra/app"
	infrascheduler "github.com/austin72905/go-infra/scheduler"
)

// Configure 同步活動狀態與庫存，再註冊排程工作。
func Configure(runtime *infraapp.Runtime, cfg conf.Jobs, operations domain.Operations) error {
	if err := jobs.Prepare(context.Background(), operations); err != nil {
		return err
	}
	return registerJobs(runtime, cfg, operations)
}

func registerJobs(runtime *infraapp.Runtime, cfg conf.Jobs, booking domain.Operations) error {
	scheduler := infrascheduler.Register(runtime, "")
	jobGuards := jobs.NewJobGuard()

	_, err := scheduler.AddFuncJobWithName("*/1 * * * * *", "queue-promote-ready", func(ctx context.Context) {
		jobGuards.Run(ctx, "queue-promote-ready", func(ctx context.Context) {
			now := time.Now()
			if err := booking.PromoteReady(ctx, now); err != nil {
				log.Error(ctx, "scheduler job failed", err, "job_name", "queue-promote-ready")
			}
		})
	})
	if err != nil {
		return fmt.Errorf("register scheduler job queue-promote-ready: %w", err)
	}

	_, err = scheduler.AddFuncJobWithName("*/5 * * * * *", "order-expire-sweep", func(ctx context.Context) {
		jobGuards.Run(ctx, "order-expire-sweep", func(ctx context.Context) {
			count, err := booking.SweepExpiredOrders(ctx, bookingcore.SweepExpiredOrdersInput{
				Now:   time.Now(),
				Limit: cfg.OrderExpireLimit,
			})
			if err != nil {
				log.Error(ctx, "scheduler job failed", err, "job_name", "order-expire-sweep")
				return
			}
			if count > 0 {
				log.Info(ctx, "scheduler job completed", "job_name", "order-expire-sweep", "expired_count", count)
			}
		})
	})
	if err != nil {
		return fmt.Errorf("register scheduler job order-expire-sweep: %w", err)
	}

	_, err = scheduler.AddFuncJobWithName("*/5 * * * * *", "reservation-expire-sweep", func(ctx context.Context) {
		jobGuards.Run(ctx, "reservation-expire-sweep", func(ctx context.Context) {
			count, err := booking.SweepExpiredReservations(ctx, time.Now(), cfg.OrderExpireLimit)
			if err != nil {
				log.Error(ctx, "scheduler job failed", err, "job_name", "reservation-expire-sweep", "expired_count", count)
				return
			}
			if count > 0 {
				log.Info(ctx, "scheduler job completed", "job_name", "reservation-expire-sweep", "expired_count", count)
			}
		})
	})
	if err != nil {
		return fmt.Errorf("register scheduler job reservation-expire-sweep: %w", err)
	}

	_, err = scheduler.AddFuncJobWithName("*/5 * * * * *", "event-status-advance", func(ctx context.Context) {
		jobGuards.Run(ctx, "event-status-advance", func(ctx context.Context) {
			count, err := booking.AdvanceEventStatuses(ctx, time.Now())
			if err != nil {
				log.Error(ctx, "scheduler job failed", err, "job_name", "event-status-advance")
				return
			}
			if count > 0 {
				log.Info(ctx, "scheduler job completed", "job_name", "event-status-advance", "advanced_count", count)
			}
		})
	})
	if err != nil {
		return fmt.Errorf("register scheduler job event-status-advance: %w", err)
	}

	_, err = scheduler.AddFuncJobWithName("*/1 * * * * *", "purchase-token-cleanup", func(ctx context.Context) {
		jobGuards.Run(ctx, "purchase-token-cleanup", func(ctx context.Context) {
			count, err := booking.CleanupExpiredPurchaseTokens(ctx, time.Now())
			if err != nil {
				log.Error(ctx, "scheduler job failed", err, "job_name", "purchase-token-cleanup")
				return
			}
			if count > 0 {
				log.Info(ctx, "scheduler job completed", "job_name", "purchase-token-cleanup", "expired_count", count)
			}
		})
	})
	if err != nil {
		return fmt.Errorf("register scheduler job purchase-token-cleanup: %w", err)
	}

	_, err = scheduler.AddFuncJobWithName("*/10 * * * * *", "queue-timeout-cleanup", func(ctx context.Context) {
		jobGuards.Run(ctx, "queue-timeout-cleanup", func(ctx context.Context) {
			count, err := booking.CleanupExpiredQueues(ctx, time.Now())
			if err != nil {
				log.Error(ctx, "scheduler job failed", err, "job_name", "queue-timeout-cleanup")
				return
			}
			if count > 0 {
				log.Info(ctx, "scheduler job completed", "job_name", "queue-timeout-cleanup", "expired_count", count)
			}
		})
	})
	if err != nil {
		return fmt.Errorf("register scheduler job queue-timeout-cleanup: %w", err)
	}

	_, err = scheduler.AddFuncJobWithName("0 * * * * *", "stock-reconcile", func(ctx context.Context) {
		jobGuards.Run(ctx, "stock-reconcile", func(ctx context.Context) {
			result, err := booking.ReconcileStock(ctx)
			if err != nil {
				log.Error(ctx, "scheduler job failed", err, "job_name", "stock-reconcile")
				return
			}
			if result.Fixed > 0 {
				log.Info(ctx, "scheduler job completed", "job_name", "stock-reconcile", "fixed_count", result.Fixed, "checked_count", result.Checked)
			}
		})
	})
	if err != nil {
		return fmt.Errorf("register scheduler job stock-reconcile: %w", err)
	}

	if cfg.PaymentEnabled {
		_, err = scheduler.AddFuncJobWithName("*/30 * * * * *", "payment-attempt-reconcile", func(ctx context.Context) {
			jobGuards.Run(ctx, "payment-attempt-reconcile", func(ctx context.Context) {
				count, err := booking.ReconcilePaymentAttempts(ctx, bookingcore.ReconcilePaymentAttemptsInput{
					Now:         time.Now(),
					Delay:       cfg.PaymentDelay,
					RetryAfter:  cfg.PaymentRetryAfter,
					Limit:       cfg.PaymentLimit,
					Workers:     cfg.PaymentWorkers,
					MaxAttempts: cfg.PaymentMaxAttempts,
				})
				if err != nil {
					log.Error(ctx, "scheduler job failed", err, "job_name", "payment-attempt-reconcile")
					return
				}
				if count > 0 {
					log.Info(ctx, "scheduler job completed", "job_name", "payment-attempt-reconcile", "completed_count", count)
				}
			})
		})
		if err != nil {
			return fmt.Errorf("register scheduler job payment-attempt-reconcile: %w", err)
		}
	}

	if cfg.OutboxEnabled {
		_, err = scheduler.AddFuncJobWithName("*/10 * * * * *", "outbox-publish", func(ctx context.Context) {
			jobGuards.Run(ctx, "outbox-publish", func(ctx context.Context) {
				count, err := booking.PublishOutboxEvents(ctx, bookingcore.PublishOutboxEventsInput{
					Now:        time.Now(),
					Limit:      cfg.OutboxLimit,
					RetryAfter: cfg.OutboxRetryAfter,
				})
				if err != nil {
					log.Error(ctx, "scheduler job failed", err, "job_name", "outbox-publish")
					return
				}
				if count > 0 {
					log.Info(ctx, "scheduler job completed", "job_name", "outbox-publish", "published_count", count)
				}
			})
		})
		if err != nil {
			return fmt.Errorf("register scheduler job outbox-publish: %w", err)
		}
	}
	return nil
}
