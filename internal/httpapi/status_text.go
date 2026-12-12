package httpapi

import (
	"buy-ticket/internal/domain"
)

// EventStatusText 將活動狀態轉換為 API 回應文字。
func EventStatusText(status domain.EventStatus) string {
	switch status {
	case domain.EventStatusDraft:
		return "DRAFT"
	case domain.EventStatusPublished:
		return "PUBLISHED"
	case domain.EventStatusOnSale:
		return "ON_SALE"
	case domain.EventStatusEnded:
		return "ENDED"
	default:
		return "UNKNOWN"
	}
}

// SectionStatusText 將票區狀態轉換為 API 回應文字。
func SectionStatusText(status domain.SectionStatus) string {
	switch status {
	case domain.SectionStatusActive:
		return "ACTIVE"
	case domain.SectionStatusInactive:
		return "INACTIVE"
	case domain.SectionStatusSoldOut:
		return "SOLD_OUT"
	default:
		return "UNKNOWN"
	}
}

// OrderStatusText 將訂單狀態轉換為 API 回應文字。
func OrderStatusText(status domain.OrderStatus) string {
	switch status {
	case domain.OrderStatusPendingPayment:
		return "PENDING_PAYMENT"
	case domain.OrderStatusPaid:
		return "PAID"
	case domain.OrderStatusExpired:
		return "EXPIRED"
	case domain.OrderStatusCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}
