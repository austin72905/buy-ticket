package repository

import (
	"context"
	"time"

	bookingdomain "buy-ticket/api-booking/domain"
	"buy-ticket/internal/apperror"
)

var ErrUserNotFound = apperror.New("USER_NOT_FOUND", "user not found")

type UserRepository interface {
	FindByID(ctx context.Context, userID int64) (*bookingdomain.User, error)
	FindByEmail(ctx context.Context, email string) (*bookingdomain.User, error)
	Save(ctx context.Context, user *bookingdomain.User) error
}

type IdempotencyRepository interface {
	FindByKeyAndEndpoint(ctx context.Context, userID int64, key, endpoint string) (*bookingdomain.IdempotencyKey, error)
	Create(ctx context.Context, record *bookingdomain.IdempotencyKey) error
	Complete(ctx context.Context, userID int64, key, endpoint string, status int, responseBody []byte, now time.Time) error
}
