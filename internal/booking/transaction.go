package booking

import (
	db "buy-ticket/db/sqlc"
	"buy-ticket/internal/domain"
	"buy-ticket/internal/repository"
	"context"
	"errors"
	"time"

	"github.com/avast/retry-go/v4"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type bookingRepos struct {
	event          repository.EventRepository
	section        repository.SectionRepository
	reservation    repository.ReservationRepository
	order          repository.OrderRepository
	payment        repository.PaymentRepository
	paymentAttempt repository.PaymentAttemptRepository
	outbox         repository.OutboxEventRepository
}

func findOrderForUpdate(ctx context.Context, repo repository.OrderRepository, orderID int64) (*domain.Order, error) {
	if stateRepo, ok := repo.(repository.OrderStateRepository); ok {
		return stateRepo.FindByIDForUpdate(ctx, orderID)
	}
	return repo.FindByID(ctx, orderID)
}

func updateOrderStatus(ctx context.Context, repo repository.OrderRepository, orderID int64, expectedStatus, status domain.OrderStatus, paidAt *time.Time, updatedAt time.Time) error {
	if stateRepo, ok := repo.(repository.OrderStateRepository); ok {
		return stateRepo.UpdateStatus(ctx, orderID, expectedStatus, status, paidAt, updatedAt)
	}

	order, err := repo.FindByID(ctx, orderID)
	if err != nil {
		return err
	}
	if order.Status != expectedStatus {
		return repository.ErrResourceStateConflict
	}
	updatedOrder := *order
	updatedOrder.Status = status
	updatedOrder.UpdatedAt = updatedAt
	return repo.Save(ctx, &updatedOrder)
}

func findReservationForUpdate(ctx context.Context, repo repository.ReservationRepository, reservationID int64) (*domain.Reservation, error) {
	if stateRepo, ok := repo.(repository.ReservationStateRepository); ok {
		return stateRepo.FindByIDForUpdate(ctx, reservationID)
	}
	return repo.FindByID(ctx, reservationID)
}

func updateReservationStatus(ctx context.Context, repo repository.ReservationRepository, reservation *domain.Reservation, expectedStatus domain.ReservationStatus) error {
	if stateRepo, ok := repo.(repository.ReservationStateRepository); ok {
		return stateRepo.UpdateStatus(ctx, reservation, expectedStatus)
	}
	return repo.Save(ctx, reservation)
}

func (s *BookingService) withTx(ctx context.Context, fn func(bookingRepos) error) error {
	return withTransaction(ctx, s.DB, bookingRepos{
		event: s.EventRepo, section: s.SectionRepo, reservation: s.ReservationRepo, order: s.OrderRepo,
	}, fn)
}

func (s *PaymentService) withTx(ctx context.Context, fn func(bookingRepos) error) error {
	repos := bookingRepos{
		section: s.SectionRepo, reservation: s.ReservationRepo, order: s.OrderRepo,
		payment: s.PaymentRepo, paymentAttempt: s.PaymentAttemptRepo, outbox: s.OutboxRepo,
	}
	if s.DB == nil {
		return fn(repos)
	}

	return retry.Do(
		func() error { return withTransaction(ctx, s.DB, repos, fn) },
		retry.Context(ctx),
		retry.Attempts(3),
		retry.Delay(25*time.Millisecond),
		retry.LastErrorOnly(true),
		retry.RetryIf(isRetryablePaymentTransactionError),
	)
}

func isRetryablePaymentTransactionError(err error) bool {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return false
	}
	return pgErr.Code == "40001" || pgErr.Code == "40P01"
}

// withTransaction 讓訂單、庫存、付款和待發事件共用同一筆資料庫交易。
func withTransaction(ctx context.Context, pool *pgxpool.Pool, fallback bookingRepos, fn func(bookingRepos) error) error {
	if pool == nil {
		return fn(fallback)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	queries := db.New(tx)
	repos := bookingRepos{
		event:          repository.NewPostgresEventRepository(queries),
		section:        repository.NewPostgresSectionRepository(queries),
		reservation:    repository.NewPostgresReservationRepository(queries),
		order:          repository.NewPostgresOrderRepository(queries),
		payment:        repository.NewPostgresPaymentRepository(queries),
		paymentAttempt: repository.NewPostgresPaymentAttemptRepository(queries),
		outbox:         repository.NewPostgresOutboxEventRepository(queries),
	}

	if err := fn(repos); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
