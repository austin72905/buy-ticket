package repository

import (
	"context"
	"errors"
	"time"

	"buy-ticket/internal/domain"
)

var ErrPaymentAttemptNotFound = errors.New("payment attempt not found")
var ErrIdempotencyKeyNotFound = errors.New("idempotency key not found")
var ErrResourceVersionConflict = errors.New("resource has been modified, please reload")
var ErrReservationSnapshotMismatch = errors.New("reservation snapshot mismatch")
var ErrOrderReservationMismatch = errors.New("order reservation mismatch")
var ErrPaymentOrderMismatch = errors.New("payment order mismatch")
var ErrResourceStateConflict = errors.New("resource state has changed")
var ErrUniqueConstraintViolation = errors.New("unique constraint violation")

type EventRepository interface {
	FindByID(ctx context.Context, eventID int64) (*domain.Event, error)
	List(ctx context.Context) ([]domain.Event, error)
}

type EventStatusAdvancer interface {
	AdvanceEventStatuses(ctx context.Context, now time.Time) (int64, error)
}

type SectionRepository interface {
	FindByEventAndID(ctx context.Context, eventID, sectionID int64) (*domain.Section, error)
	ListAll(ctx context.Context) ([]domain.Section, error)
	ListByEventID(ctx context.Context, eventID int64) ([]domain.Section, error)
	ReserveInventory(ctx context.Context, eventID, sectionID int64, quantity int, now time.Time) (*domain.Section, error)
	ReleaseInventory(ctx context.Context, eventID, sectionID int64, quantity int, now time.Time) (*domain.Section, error)
	ConfirmSale(ctx context.Context, eventID, sectionID int64, quantity int, now time.Time) (*domain.Section, error)
	Save(ctx context.Context, section *domain.Section) error
}

type ReservationRepository interface {
	ListExpiredHolding(ctx context.Context, now time.Time, limit int) ([]domain.Reservation, error)
	FindByID(ctx context.Context, reservationID int64) (*domain.Reservation, error)
	FindActiveByUserAndEvent(ctx context.Context, userID, eventID int64, now time.Time) (*domain.Reservation, error)
	ListByUserID(ctx context.Context, userID int64) ([]domain.Reservation, error)
	CreateFromEventSection(ctx context.Context, reservation *domain.Reservation, event *domain.Event, section *domain.Section) error
	Save(ctx context.Context, reservation *domain.Reservation) error
}

type ReservationStateRepository interface {
	FindByIDForUpdate(ctx context.Context, reservationID int64) (*domain.Reservation, error)
	UpdateStatus(ctx context.Context, reservation *domain.Reservation, expectedStatus domain.ReservationStatus) error
}

type OrderRepository interface {
	HasOrderForReservation(ctx context.Context, reservationID int64) (bool, error)
	FindByID(ctx context.Context, orderID int64) (*domain.Order, error)
	FindByOrderNo(ctx context.Context, orderNo string) (*domain.Order, error)
	ListExpiredPending(ctx context.Context, now time.Time, limit int) ([]domain.Order, error)
	ListByUserID(ctx context.Context, userID int64) ([]domain.Order, error)
	CreateFromReservation(ctx context.Context, order *domain.Order, reservation *domain.Reservation) error
	Save(ctx context.Context, order *domain.Order) error
}

type OrderStateRepository interface {
	FindByIDForUpdate(ctx context.Context, orderID int64) (*domain.Order, error)
	UpdateStatus(ctx context.Context, order *domain.Order, expectedStatus domain.OrderStatus) error
}

type PaymentRepository interface {
	FindByPaymentNo(ctx context.Context, paymentNo string) (*domain.Payment, error)
	ListByUserID(ctx context.Context, userID int64) ([]domain.Payment, error)
	CreateFromOrder(ctx context.Context, payment *domain.Payment, order *domain.Order) error
	Save(ctx context.Context, payment *domain.Payment) error
}

type PaymentAttemptRepository interface {
	FindByMerchantTradeNo(ctx context.Context, merchantTradeNo string) (*domain.PaymentAttempt, error)
	FindByIdempotencyKey(ctx context.Context, orderID int64, idempotencyKey string) (*domain.PaymentAttempt, error)
	ListByOrderID(ctx context.Context, orderID int64) ([]domain.PaymentAttempt, error)
	ListReconcileCandidates(ctx context.Context, now time.Time, cutoff time.Time, limit int, maxAttempts int) ([]domain.PaymentAttempt, error)
	Save(ctx context.Context, attempt *domain.PaymentAttempt) error
}

type OutboxEventRepository interface {
	Create(ctx context.Context, event *domain.OutboxEvent) error
	ListPending(ctx context.Context, now time.Time, limit int) ([]domain.OutboxEvent, error)
	UpdatePublishState(ctx context.Context, event *domain.OutboxEvent) error
}
