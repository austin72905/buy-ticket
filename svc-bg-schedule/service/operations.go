package service

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	bookingcore "buy-ticket/internal/booking"
	"buy-ticket/svc-bg-schedule/domain"
)

type operations struct {
	*bookingcore.BookingService
	payments *bookingcore.PaymentService
}

// NewOperations 將共用售票交易服務提供給排程工作。
func NewOperations(booking *bookingcore.BookingService, payments *bookingcore.PaymentService) domain.Operations {
	return operations{BookingService: booking, payments: payments}
}

func (o operations) PromoteReady(ctx context.Context, now time.Time) error {
	return o.QueueStore.PromoteReady(ctx, now)
}

func (o operations) ReconcilePaymentAttempts(ctx context.Context, input bookingcore.ReconcilePaymentAttemptsInput) (int, error) {
	return o.payments.ReconcilePaymentAttempts(ctx, input)
}

func (o operations) PublishOutboxEvents(ctx context.Context, input bookingcore.PublishOutboxEventsInput) (int, error) {
	return o.payments.PublishOutboxEvents(ctx, input)
}

// Prepare 在排程啟動前推進活動狀態，並重建庫存。
func Prepare(ctx context.Context, jobs domain.Operations) error {
	count, err := jobs.AdvanceEventStatuses(ctx, time.Now())
	if err != nil {
		return fmt.Errorf("advance event statuses on startup: %w", err)
	}
	if count > 0 {
		slog.Info("event status advanced on startup", "count", count)
	}
	if err := jobs.RebuildStock(ctx); err != nil {
		return fmt.Errorf("rebuild stock on startup: %w", err)
	}
	return nil
}
