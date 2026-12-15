package repository

import (
	"context"
	"errors"
	"time"

	bookingdomain "buy-ticket/api-booking/domain"
	db "buy-ticket/db/sqlc"
	shared "buy-ticket/internal/repository"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type PostgresUserRepository struct {
	queries *db.Queries
}

type PostgresIdempotencyRepository struct {
	queries *db.Queries
}

func NewPostgresUserRepository(queries *db.Queries) *PostgresUserRepository {
	return &PostgresUserRepository{queries: queries}
}

func NewPostgresIdempotencyRepository(queries *db.Queries) *PostgresIdempotencyRepository {
	return &PostgresIdempotencyRepository{queries: queries}
}

func (r *PostgresUserRepository) FindByID(ctx context.Context, userID int64) (*bookingdomain.User, error) {
	record, err := r.queries.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return toDomainUserFromGetUserByID(record), nil
}

func (r *PostgresUserRepository) FindByEmail(ctx context.Context, email string) (*bookingdomain.User, error) {
	record, err := r.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return toDomainUserFromGetUserByEmail(record), nil
}

func (r *PostgresUserRepository) Save(ctx context.Context, user *bookingdomain.User) error {
	if user.ID == 0 {
		record, err := r.queries.CreateUser(ctx, db.CreateUserParams{
			Name:         user.Name,
			Email:        user.Email,
			PasswordHash: user.PasswordHash,
		})
		if err != nil {
			return err
		}

		*user = *toDomainUserFromCreateUser(record)
		return nil
	}

	return r.queries.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		ID:           user.ID,
		PasswordHash: user.PasswordHash,
		UpdatedAt:    shared.Timestamp(user.UpdatedAt),
	})
}

func (r *PostgresIdempotencyRepository) FindByKeyAndEndpoint(ctx context.Context, userID int64, key, endpoint string) (*bookingdomain.IdempotencyKey, error) {
	record, err := r.queries.GetIdempotencyKey(ctx, db.GetIdempotencyKeyParams{
		UserID:   userID,
		Key:      key,
		Endpoint: endpoint,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, shared.ErrIdempotencyKeyNotFound
		}
		return nil, err
	}

	return toDomainIdempotencyKey(record), nil
}

func (r *PostgresIdempotencyRepository) Create(ctx context.Context, record *bookingdomain.IdempotencyKey) error {
	created, err := r.queries.CreateIdempotencyKey(ctx, db.CreateIdempotencyKeyParams{
		Key:         record.Key,
		UserID:      record.UserID,
		Endpoint:    record.Endpoint,
		RequestHash: record.RequestHash,
		Status:      int16(record.Status),
		LockedUntil: shared.NullableTimestamp(record.LockedUntil),
		ExpiresAt:   shared.Timestamp(record.ExpiresAt),
		CreatedAt:   shared.Timestamp(record.CreatedAt),
	})
	if err != nil {
		if shared.IsUniqueConstraintViolation(err) {
			return shared.ErrUniqueConstraintViolation
		}
		return err
	}

	*record = *toDomainIdempotencyKey(created)
	return nil
}

func (r *PostgresIdempotencyRepository) Complete(ctx context.Context, userID int64, key, endpoint string, status int, responseBody []byte, now time.Time) error {
	return r.queries.CompleteIdempotencyKey(ctx, db.CompleteIdempotencyKeyParams{
		UserID:         userID,
		Key:            key,
		Endpoint:       endpoint,
		Status:         int16(bookingdomain.IdempotencyStatusCompleted),
		ResponseStatus: nullablePgInt4(status),
		ResponseBody:   responseBody,
		UpdatedAt:      shared.Timestamp(now),
	})
}

func toDomainUserFromGetUserByID(record db.GetUserByIDRow) *bookingdomain.User {
	return &bookingdomain.User{
		ID:           record.ID,
		Name:         record.Name,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		CreatedAt:    record.CreatedAt.Time,
		UpdatedAt:    record.UpdatedAt.Time,
	}
}

func toDomainUserFromGetUserByEmail(record db.GetUserByEmailRow) *bookingdomain.User {
	return &bookingdomain.User{
		ID:           record.ID,
		Name:         record.Name,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		CreatedAt:    record.CreatedAt.Time,
		UpdatedAt:    record.UpdatedAt.Time,
	}
}

func toDomainUserFromCreateUser(record db.CreateUserRow) *bookingdomain.User {
	return &bookingdomain.User{
		ID:           record.ID,
		Name:         record.Name,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		CreatedAt:    record.CreatedAt.Time,
		UpdatedAt:    record.UpdatedAt.Time,
	}
}

func toDomainIdempotencyKey(record db.IdempotencyKey) *bookingdomain.IdempotencyKey {
	idempotencyKey := &bookingdomain.IdempotencyKey{
		ID:           record.ID,
		Key:          record.Key,
		UserID:       record.UserID,
		Endpoint:     record.Endpoint,
		RequestHash:  record.RequestHash,
		Status:       bookingdomain.IdempotencyStatus(record.Status),
		ResponseBody: record.ResponseBody,
		ExpiresAt:    record.ExpiresAt.Time,
		CreatedAt:    record.CreatedAt.Time,
		UpdatedAt:    record.UpdatedAt.Time,
	}

	if record.ResponseStatus.Valid {
		responseStatus := int(record.ResponseStatus.Int32)
		idempotencyKey.ResponseStatus = &responseStatus
	}
	if record.LockedUntil.Valid {
		lockedUntil := record.LockedUntil.Time
		idempotencyKey.LockedUntil = &lockedUntil
	}

	return idempotencyKey
}

func nullablePgInt4(value int) pgtype.Int4 {
	return pgtype.Int4{
		Int32: int32(value),
		Valid: true,
	}
}
