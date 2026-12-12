package repository

import (
	"context"

	admindomain "buy-ticket/api-bgmanage/domain"
	"buy-ticket/internal/apperror"
	"buy-ticket/internal/domain"
)

var ErrAdminUserNotFound = apperror.New("ADMIN_USER_NOT_FOUND", "admin user not found")
var ErrOrganizerNotFound = apperror.New("ORGANIZER_NOT_FOUND", "organizer not found")

type AdminUserRepository interface {
	FindByID(ctx context.Context, adminUserID int64) (*admindomain.AdminUser, error)
	FindByEmail(ctx context.Context, email string) (*admindomain.AdminUser, error)
	List(ctx context.Context) ([]admindomain.AdminUser, error)
	Save(ctx context.Context, adminUser *admindomain.AdminUser) error
}

type OrganizerRepository interface {
	FindByID(ctx context.Context, organizerID int64) (*domain.Organizer, error)
	List(ctx context.Context) ([]domain.Organizer, error)
	Save(ctx context.Context, organizer *domain.Organizer) error
}

type AdminAuditLogRepository interface {
	Create(ctx context.Context, log *admindomain.AdminAuditLog) error
	List(ctx context.Context, filter admindomain.AdminAuditLogListFilter) ([]admindomain.AdminAuditLog, error)
}

type AdminOrderRepository interface {
	ListAdminOrders(ctx context.Context, filter admindomain.AdminOrderListFilter) ([]admindomain.AdminOrder, error)
	FindAdminOrderSensitiveByID(ctx context.Context, orderID int64) (*admindomain.AdminOrder, error)
}

type AdminEventRepository interface {
	ListAdminEvents(ctx context.Context, organizerID *int64) ([]domain.Event, error)
	FindAdminEventByID(ctx context.Context, eventID int64, organizerID *int64) (*domain.Event, error)
	CreateAdminEvent(ctx context.Context, event *domain.Event) error
	UpdateAdminEvent(ctx context.Context, event *domain.Event) error
	ListAdminEventSections(ctx context.Context, eventID int64, organizerID *int64) ([]domain.Section, error)
	CreateAdminEventSection(ctx context.Context, eventID int64, organizerID *int64, section *domain.Section) error
	UpdateAdminEventSection(ctx context.Context, eventID int64, organizerID *int64, section *domain.Section) error
}
