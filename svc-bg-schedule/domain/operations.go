package domain

import (
	"context"
	"time"

	bookingcore "buy-ticket/internal/booking"
)

// Operations 定義背景排程使用的售票業務操作。
type Operations interface {
	PromoteReady(context.Context, time.Time) error
	SweepExpiredOrders(context.Context, bookingcore.SweepExpiredOrdersInput) (int, error)
	SweepExpiredReservations(context.Context, time.Time, int) (int, error)
	AdvanceEventStatuses(context.Context, time.Time) (int64, error)
	CleanupExpiredPurchaseTokens(context.Context, time.Time) (int, error)
	CleanupExpiredQueues(context.Context, time.Time) (int, error)
	RebuildStock(context.Context) error
	ReconcileStock(context.Context) (bookingcore.StockReconcileResult, error)
	ReconcilePaymentAttempts(context.Context, bookingcore.ReconcilePaymentAttemptsInput) (int, error)
	PublishOutboxEvents(context.Context, bookingcore.PublishOutboxEventsInput) (int, error)
}
