package httpapi

import (
	"errors"
	"net/http"

	"buy-ticket/internal/apperror"
	"buy-ticket/internal/repository"
)

type AppError struct {
	Code       string
	Message    string
	HTTPStatus int
	RequestID  string
}

func newAppError(fallbackStatus int, err error) AppError {
	if err == nil {
		return AppError{
			Code:       errorCodeForStatus(fallbackStatus),
			Message:    http.StatusText(fallbackStatus),
			HTTPStatus: fallbackStatus,
		}
	}

	return AppError{
		Code:       errorCodeForError(fallbackStatus, err),
		Message:    err.Error(),
		HTTPStatus: fallbackStatus,
	}
}

func errorCodeForError(fallbackStatus int, err error) string {
	if code := apperror.Code(err); code != "" {
		return code
	}

	switch {
	case errors.Is(err, repository.ErrEventNotFound):
		return "EVENT_NOT_FOUND"
	case errors.Is(err, repository.ErrSectionNotFound):
		return "SECTION_NOT_FOUND"
	case errors.Is(err, repository.ErrReservationNotFound):
		return "RESERVATION_NOT_FOUND"
	case errors.Is(err, repository.ErrOrderNotFound):
		return "ORDER_NOT_FOUND"
	case errors.Is(err, repository.ErrPaymentNotFound):
		return "PAYMENT_NOT_FOUND"
	case errors.Is(err, repository.ErrPaymentAttemptNotFound):
		return "PAYMENT_ATTEMPT_NOT_FOUND"
	case errors.Is(err, repository.ErrIdempotencyKeyNotFound):
		return "IDEMPOTENCY_KEY_NOT_FOUND"
	case errors.Is(err, repository.ErrResourceVersionConflict):
		return "RESOURCE_VERSION_CONFLICT"
	default:
		return errorCodeForStatus(fallbackStatus)
	}
}

func errorCodeForStatus(statusCode int) string {
	switch statusCode {
	case http.StatusBadRequest:
		return "BAD_REQUEST"
	case http.StatusUnauthorized:
		return "UNAUTHORIZED"
	case http.StatusForbidden:
		return "FORBIDDEN"
	case http.StatusNotFound:
		return "NOT_FOUND"
	case http.StatusConflict:
		return "CONFLICT"
	case http.StatusTooManyRequests:
		return "TOO_MANY_REQUESTS"
	case http.StatusInternalServerError:
		return "INTERNAL_SERVER_ERROR"
	default:
		return "ERROR"
	}
}
