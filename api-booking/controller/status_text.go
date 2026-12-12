package controller

import (
	bookingcore "buy-ticket/internal/booking"
	"buy-ticket/internal/domain"
)

func reservationStatusText(status domain.ReservationStatus) string {
	switch status {
	case domain.ReservationStatusHolding:
		return "HOLDING"
	case domain.ReservationStatusConfirmed:
		return "CONFIRMED"
	case domain.ReservationStatusExpired:
		return "EXPIRED"
	case domain.ReservationStatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

func paymentStatusText(status domain.PaymentStatus) string {
	switch status {
	case domain.PaymentStatusPending:
		return "PENDING"
	case domain.PaymentStatusPaid:
		return "PAID"
	case domain.PaymentStatusFailed:
		return "FAILED"
	case domain.PaymentStatusRefunded:
		return "REFUNDED"
	default:
		return "UNKNOWN"
	}
}

func paymentAttemptStatusText(status domain.PaymentAttemptStatus) string {
	switch status {
	case domain.PaymentAttemptStatusProcessing:
		return "PROCESSING"
	case domain.PaymentAttemptStatusSucceeded:
		return "SUCCEEDED"
	case domain.PaymentAttemptStatusFailed:
		return "FAILED"
	case domain.PaymentAttemptStatusTimeout:
		return "TIMEOUT"
	case domain.PaymentAttemptStatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

func queueStatusText(status bookingcore.QueueStatus) string {
	switch status {
	case bookingcore.QueueStatusWaiting:
		return "WAITING"
	case bookingcore.QueueStatusReady:
		return "READY"
	case bookingcore.QueueStatusExpired:
		return "EXPIRED"
	default:
		return "UNKNOWN"
	}
}
