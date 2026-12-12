package controller

import (
	"buy-ticket/api-bgmanage/domain"
	shareddomain "buy-ticket/internal/domain"
)

func adminUserStatusText(status domain.AdminUserStatus) string {
	switch status {
	case domain.AdminUserStatusActive:
		return "ACTIVE"
	case domain.AdminUserStatusDisabled:
		return "DISABLED"
	default:
		return "UNKNOWN"
	}
}

func organizerStatusText(status shareddomain.OrganizerStatus) string {
	switch status {
	case shareddomain.OrganizerStatusActive:
		return "ACTIVE"
	case shareddomain.OrganizerStatusDisabled:
		return "DISABLED"
	default:
		return "UNKNOWN"
	}
}
