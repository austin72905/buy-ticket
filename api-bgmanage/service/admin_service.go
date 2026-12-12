package service

import (
	"context"
	"errors"
	"strings"
	"time"

	admindomain "buy-ticket/api-bgmanage/domain"
	adminrepo "buy-ticket/api-bgmanage/repository"
	"buy-ticket/internal/apperror"
	"buy-ticket/internal/domain"
	"buy-ticket/internal/eventcache"
	"buy-ticket/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidAdminRevealReason = apperror.New("INVALID_ADMIN_REVEAL_REASON", "admin reveal reason is required")
var ErrInvalidAdminInput = apperror.New("INVALID_ADMIN_INPUT", "invalid admin input")

type AdminService struct {
	EventCache        *eventcache.Cache
	AdminUserRepo     adminrepo.AdminUserRepository
	OrganizerRepo     adminrepo.OrganizerRepository
	AdminOrderRepo    adminrepo.AdminOrderRepository
	AdminEventRepo    adminrepo.AdminEventRepository
	AdminAuditLogRepo adminrepo.AdminAuditLogRepository
}

type ListAdminOrdersInput struct {
	AdminUser       *admindomain.AdminUser
	EventID         int64
	UserID          int64
	Status          domain.OrderStatus
	CursorCreatedAt *time.Time
	CursorID        int64
	Limit           int
}

type ListAdminAuditLogsInput struct {
	AdminUser       *admindomain.AdminUser
	CursorCreatedAt *time.Time
	CursorID        int64
	Limit           int
}

type RevealOrderSensitiveInput struct {
	AdminUser *admindomain.AdminUser
	OrderID   int64
	Reason    string
	IPAddress *string
	UserAgent *string
}

type CreateOrganizerInput struct {
	AdminUser *admindomain.AdminUser
	Name      string
}

type UpdateOrganizerInput struct {
	AdminUser       *admindomain.AdminUser
	ID              int64
	ExpectedVersion int64
	Name            *string
	Status          *domain.OrganizerStatus
	IPAddress       *string
	UserAgent       *string
}

type CreateAdminUserInput struct {
	AdminUser   *admindomain.AdminUser
	OrganizerID *int64
	Name        string
	Email       string
	Password    string
	Role        admindomain.AdminRole
}

type UpdateAdminUserInput struct {
	AdminUser       *admindomain.AdminUser
	ID              int64
	ExpectedVersion int64
	OrganizerID     *int64
	Name            *string
	Email           *string
	Password        *string
	Role            *admindomain.AdminRole
	Status          *admindomain.AdminUserStatus
	IPAddress       *string
	UserAgent       *string
}

type CreateAdminEventInput struct {
	AdminUser   *admindomain.AdminUser
	OrganizerID int64
	Name        string
	Venue       string
	Status      domain.EventStatus
	StartAt     time.Time
	EndAt       time.Time
	SaleStartAt time.Time
	SaleEndAt   time.Time
}

type UpdateAdminEventInput struct {
	AdminUser       *admindomain.AdminUser
	EventID         int64
	ExpectedVersion int64
	OrganizerID     *int64
	Name            *string
	Venue           *string
	Status          *domain.EventStatus
	StartAt         *time.Time
	EndAt           *time.Time
	SaleStartAt     *time.Time
	SaleEndAt       *time.Time
	IPAddress       *string
	UserAgent       *string
}

type CreateAdminSectionInput struct {
	AdminUser     *admindomain.AdminUser
	EventID       int64
	Name          string
	Price         int64
	TotalQuantity int
	PurchaseLimit int
	Status        domain.SectionStatus
}

type UpdateAdminSectionInput struct {
	AdminUser       *admindomain.AdminUser
	EventID         int64
	SectionID       int64
	ExpectedVersion int64
	Name            *string
	Price           *int64
	TotalQuantity   *int
	PurchaseLimit   *int
	Status          *domain.SectionStatus
	IPAddress       *string
	UserAgent       *string
}

func NewAdminService(
	adminUserRepo adminrepo.AdminUserRepository,
	organizerRepo adminrepo.OrganizerRepository,
	adminOrderRepo adminrepo.AdminOrderRepository,
	adminEventRepo adminrepo.AdminEventRepository,
	adminAuditLogRepo adminrepo.AdminAuditLogRepository,
) *AdminService {
	return &AdminService{
		AdminUserRepo:     adminUserRepo,
		OrganizerRepo:     organizerRepo,
		AdminOrderRepo:    adminOrderRepo,
		AdminEventRepo:    adminEventRepo,
		AdminAuditLogRepo: adminAuditLogRepo,
	}
}

func (s *AdminService) ListAdminUsers(ctx context.Context, adminUser *admindomain.AdminUser) ([]admindomain.AdminUser, error) {
	if adminUser == nil {
		return nil, apperror.ErrUnauthorized
	}
	if !adminUser.IsSuperAdmin() {
		return nil, ErrForbidden
	}
	return s.AdminUserRepo.List(ctx)
}

func (s *AdminService) CreateAdminUser(ctx context.Context, input CreateAdminUserInput) (*admindomain.AdminUser, error) {
	if input.AdminUser == nil {
		return nil, apperror.ErrUnauthorized
	}
	if !input.AdminUser.IsSuperAdmin() {
		return nil, ErrForbidden
	}

	name := strings.TrimSpace(input.Name)
	email := strings.TrimSpace(strings.ToLower(input.Email))
	password := strings.TrimSpace(input.Password)
	if name == "" || email == "" || password == "" || input.Role == "" {
		return nil, ErrInvalidAdminInput
	}
	if input.Role != admindomain.AdminRoleSuperAdmin && input.Role != admindomain.AdminRoleEventAdmin {
		return nil, ErrInvalidAdminInput
	}
	if input.Role == admindomain.AdminRoleEventAdmin {
		if input.OrganizerID == nil || *input.OrganizerID == 0 {
			return nil, ErrInvalidAdminInput
		}
		if _, err := s.OrganizerRepo.FindByID(ctx, *input.OrganizerID); err != nil {
			return nil, err
		}
	}

	if _, err := s.AdminUserRepo.FindByEmail(ctx, email); err == nil {
		return nil, ErrInvalidAdminInput
	} else if !errors.Is(err, adminrepo.ErrAdminUserNotFound) {
		return nil, err
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	created := &admindomain.AdminUser{
		OrganizerID:  input.OrganizerID,
		Name:         name,
		Email:        email,
		PasswordHash: string(passwordHash),
		Role:         input.Role,
		Status:       admindomain.AdminUserStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.AdminUserRepo.Save(ctx, created); err != nil {
		return nil, err
	}
	return created, nil
}

func (s *AdminService) UpdateAdminUser(ctx context.Context, input UpdateAdminUserInput) (*admindomain.AdminUser, error) {
	if input.AdminUser == nil {
		return nil, apperror.ErrUnauthorized
	}
	if !input.AdminUser.IsSuperAdmin() {
		return nil, ErrForbidden
	}
	if input.ID == 0 {
		return nil, ErrInvalidAdminInput
	}
	if input.ExpectedVersion <= 0 {
		return nil, ErrInvalidAdminInput
	}

	adminUser, err := s.AdminUserRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	if adminUser.Version != input.ExpectedVersion {
		return nil, repository.ErrResourceVersionConflict
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrInvalidAdminInput
		}
		adminUser.Name = name
	}
	if input.Email != nil {
		email := strings.TrimSpace(strings.ToLower(*input.Email))
		if email == "" {
			return nil, ErrInvalidAdminInput
		}
		existing, err := s.AdminUserRepo.FindByEmail(ctx, email)
		if err == nil && existing.ID != adminUser.ID {
			return nil, ErrInvalidAdminInput
		}
		if err != nil && !errors.Is(err, adminrepo.ErrAdminUserNotFound) {
			return nil, err
		}
		adminUser.Email = email
	}
	if input.Password != nil {
		password := strings.TrimSpace(*input.Password)
		if len(password) < 4 {
			return nil, ErrInvalidAdminInput
		}
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		adminUser.PasswordHash = string(passwordHash)
	}
	if input.Role != nil {
		if *input.Role != admindomain.AdminRoleSuperAdmin && *input.Role != admindomain.AdminRoleEventAdmin {
			return nil, ErrInvalidAdminInput
		}
		adminUser.Role = *input.Role
	}
	if input.OrganizerID != nil || adminUser.IsSuperAdmin() {
		adminUser.OrganizerID = input.OrganizerID
	}
	if input.Status != nil {
		if *input.Status < admindomain.AdminUserStatusActive || *input.Status > admindomain.AdminUserStatusDisabled {
			return nil, ErrInvalidAdminInput
		}
		if input.AdminUser.ID == adminUser.ID && *input.Status == admindomain.AdminUserStatusDisabled {
			return nil, ErrInvalidAdminInput
		}
		adminUser.Status = *input.Status
	}
	if adminUser.IsSuperAdmin() {
		adminUser.OrganizerID = nil
	}
	if adminUser.IsEventAdmin() {
		if adminUser.OrganizerID == nil || *adminUser.OrganizerID == 0 {
			return nil, ErrInvalidAdminInput
		}
		if _, err := s.OrganizerRepo.FindByID(ctx, *adminUser.OrganizerID); err != nil {
			return nil, err
		}
	}

	adminUser.UpdatedAt = time.Now()
	if err := s.AdminUserRepo.Save(ctx, adminUser); err != nil {
		return nil, err
	}
	if err := s.writeAdminAuditLog(ctx, input.AdminUser, "ADMIN_USER_UPDATE", "ADMIN_USER", adminUser.ID, "update admin user", input.IPAddress, input.UserAgent); err != nil {
		return nil, err
	}
	return adminUser, nil
}

func (s *AdminService) ListOrganizers(ctx context.Context, adminUser *admindomain.AdminUser) ([]domain.Organizer, error) {
	if adminUser == nil {
		return nil, apperror.ErrUnauthorized
	}
	if !adminUser.IsSuperAdmin() {
		return nil, ErrForbidden
	}
	return s.OrganizerRepo.List(ctx)
}

func (s *AdminService) CreateOrganizer(ctx context.Context, input CreateOrganizerInput) (*domain.Organizer, error) {
	if input.AdminUser == nil {
		return nil, apperror.ErrUnauthorized
	}
	if !input.AdminUser.IsSuperAdmin() {
		return nil, ErrForbidden
	}

	name := strings.TrimSpace(input.Name)
	if name == "" {
		return nil, ErrInvalidAdminInput
	}

	now := time.Now()
	organizer := &domain.Organizer{
		Name:      name,
		Status:    domain.OrganizerStatusActive,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.OrganizerRepo.Save(ctx, organizer); err != nil {
		return nil, err
	}
	return organizer, nil
}

func (s *AdminService) UpdateOrganizer(ctx context.Context, input UpdateOrganizerInput) (*domain.Organizer, error) {
	if input.AdminUser == nil {
		return nil, apperror.ErrUnauthorized
	}
	if !input.AdminUser.IsSuperAdmin() {
		return nil, ErrForbidden
	}
	if input.ID == 0 {
		return nil, ErrInvalidAdminInput
	}
	if input.ExpectedVersion <= 0 {
		return nil, ErrInvalidAdminInput
	}

	organizer, err := s.OrganizerRepo.FindByID(ctx, input.ID)
	if err != nil {
		return nil, err
	}
	if organizer.Version != input.ExpectedVersion {
		return nil, repository.ErrResourceVersionConflict
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrInvalidAdminInput
		}
		organizer.Name = name
	}
	if input.Status != nil {
		if *input.Status < domain.OrganizerStatusActive || *input.Status > domain.OrganizerStatusDisabled {
			return nil, ErrInvalidAdminInput
		}
		organizer.Status = *input.Status
	}

	organizer.UpdatedAt = time.Now()
	if err := s.OrganizerRepo.Save(ctx, organizer); err != nil {
		return nil, err
	}
	if err := s.writeAdminAuditLog(ctx, input.AdminUser, "ORGANIZER_UPDATE", "ORGANIZER", organizer.ID, "update organizer", input.IPAddress, input.UserAgent); err != nil {
		return nil, err
	}
	return organizer, nil
}

func (s *AdminService) ListOrders(ctx context.Context, input ListAdminOrdersInput) ([]admindomain.AdminOrder, error) {
	filter := admindomain.AdminOrderListFilter{
		EventID: input.EventID,
		UserID:  input.UserID,
		Status:  input.Status,
		Cursor: admindomain.AdminOrderListCursor{
			CreatedAt: input.CursorCreatedAt,
			ID:        input.CursorID,
		},
		Limit: normalizeAdminListLimit(input.Limit),
	}

	organizerID, err := adminOrganizerScope(input.AdminUser)
	if err != nil {
		return nil, err
	}
	filter.OrganizerID = organizerID

	return s.AdminOrderRepo.ListAdminOrders(ctx, filter)
}

func (s *AdminService) ListEvents(ctx context.Context, adminUser *admindomain.AdminUser) ([]domain.Event, error) {
	organizerID, err := adminOrganizerScope(adminUser)
	if err != nil {
		return nil, err
	}

	return s.AdminEventRepo.ListAdminEvents(ctx, organizerID)
}

func (s *AdminService) CreateEvent(ctx context.Context, input CreateAdminEventInput) (*domain.Event, error) {
	organizerID, err := adminOrganizerScope(input.AdminUser)
	if err != nil {
		return nil, err
	}

	targetOrganizerID := input.OrganizerID
	if organizerID != nil {
		targetOrganizerID = *organizerID
	} else if targetOrganizerID == 0 {
		return nil, ErrInvalidAdminInput
	}
	if _, err := s.OrganizerRepo.FindByID(ctx, targetOrganizerID); err != nil {
		return nil, err
	}

	name := strings.TrimSpace(input.Name)
	venue := strings.TrimSpace(input.Venue)
	status := input.Status
	if status == 0 {
		status = domain.EventStatusDraft
	}
	if name == "" || venue == "" || input.StartAt.IsZero() || input.EndAt.IsZero() || input.SaleStartAt.IsZero() || input.SaleEndAt.IsZero() {
		return nil, ErrInvalidAdminInput
	}
	if !input.StartAt.Before(input.EndAt) || !input.SaleStartAt.Before(input.SaleEndAt) {
		return nil, ErrInvalidAdminInput
	}
	if status < domain.EventStatusDraft || status > domain.EventStatusEnded {
		return nil, ErrInvalidAdminInput
	}

	event := &domain.Event{
		OrganizerID: targetOrganizerID,
		Name:        name,
		Venue:       venue,
		Status:      status,
		StartAt:     input.StartAt,
		EndAt:       input.EndAt,
		SaleStartAt: input.SaleStartAt,
		SaleEndAt:   input.SaleEndAt,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
	if err := s.AdminEventRepo.CreateAdminEvent(ctx, event); err != nil {
		return nil, err
	}
	s.EventCache.Invalidate(ctx)
	return event, nil
}

func (s *AdminService) UpdateEvent(ctx context.Context, input UpdateAdminEventInput) (*domain.Event, error) {
	organizerID, err := adminOrganizerScope(input.AdminUser)
	if err != nil {
		return nil, err
	}
	if input.EventID == 0 {
		return nil, ErrInvalidAdminInput
	}
	if input.ExpectedVersion <= 0 {
		return nil, ErrInvalidAdminInput
	}

	event, err := s.AdminEventRepo.FindAdminEventByID(ctx, input.EventID, organizerID)
	if err != nil {
		return nil, err
	}
	if event.Version != input.ExpectedVersion {
		return nil, repository.ErrResourceVersionConflict
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrInvalidAdminInput
		}
		event.Name = name
	}
	if input.Venue != nil {
		venue := strings.TrimSpace(*input.Venue)
		if venue == "" {
			return nil, ErrInvalidAdminInput
		}
		event.Venue = venue
	}
	if input.OrganizerID != nil {
		if organizerID != nil {
			if *input.OrganizerID != event.OrganizerID {
				return nil, ErrForbidden
			}
		} else {
			if _, err := s.OrganizerRepo.FindByID(ctx, *input.OrganizerID); err != nil {
				return nil, err
			}
			event.OrganizerID = *input.OrganizerID
		}
	}
	if input.Status != nil {
		if *input.Status < domain.EventStatusDraft || *input.Status > domain.EventStatusEnded {
			return nil, ErrInvalidAdminInput
		}
		if *input.Status == domain.EventStatusOnSale {
			return nil, ErrInvalidAdminInput
		}
		event.Status = *input.Status
	}
	if input.StartAt != nil {
		event.StartAt = *input.StartAt
	}
	if input.EndAt != nil {
		event.EndAt = *input.EndAt
	}
	if input.SaleStartAt != nil {
		event.SaleStartAt = *input.SaleStartAt
	}
	if input.SaleEndAt != nil {
		event.SaleEndAt = *input.SaleEndAt
	}
	if event.Name == "" || event.Venue == "" || event.StartAt.IsZero() || event.EndAt.IsZero() || event.SaleStartAt.IsZero() || event.SaleEndAt.IsZero() {
		return nil, ErrInvalidAdminInput
	}
	if !event.StartAt.Before(event.EndAt) || !event.SaleStartAt.Before(event.SaleEndAt) {
		return nil, ErrInvalidAdminInput
	}

	event.UpdatedAt = time.Now()
	if err := s.AdminEventRepo.UpdateAdminEvent(ctx, event); err != nil {
		return nil, err
	}
	s.EventCache.Invalidate(ctx)
	if err := s.writeAdminAuditLog(ctx, input.AdminUser, "EVENT_UPDATE", "EVENT", event.ID, "update event", input.IPAddress, input.UserAgent); err != nil {
		return nil, err
	}
	return event, nil
}

func (s *AdminService) GetEvent(ctx context.Context, adminUser *admindomain.AdminUser, eventID int64) (*domain.Event, error) {
	organizerID, err := adminOrganizerScope(adminUser)
	if err != nil {
		return nil, err
	}

	return s.AdminEventRepo.FindAdminEventByID(ctx, eventID, organizerID)
}

func (s *AdminService) CreateEventSection(ctx context.Context, input CreateAdminSectionInput) (*domain.Section, error) {
	organizerID, err := adminOrganizerScope(input.AdminUser)
	if err != nil {
		return nil, err
	}

	status := input.Status
	if status == 0 {
		status = domain.SectionStatusActive
	}
	name := strings.TrimSpace(input.Name)
	if input.EventID == 0 || name == "" || input.Price < 0 || input.TotalQuantity <= 0 || input.PurchaseLimit <= 0 {
		return nil, ErrInvalidAdminInput
	}
	if input.PurchaseLimit > input.TotalQuantity {
		return nil, ErrInvalidAdminInput
	}
	if status < domain.SectionStatusActive || status > domain.SectionStatusSoldOut {
		return nil, ErrInvalidAdminInput
	}

	section := &domain.Section{
		EventID:       input.EventID,
		Name:          name,
		Price:         input.Price,
		TotalQuantity: input.TotalQuantity,
		PurchaseLimit: input.PurchaseLimit,
		Status:        status,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	if err := s.AdminEventRepo.CreateAdminEventSection(ctx, input.EventID, organizerID, section); err != nil {
		return nil, err
	}
	s.EventCache.Invalidate(ctx)
	return section, nil
}

func (s *AdminService) UpdateEventSection(ctx context.Context, input UpdateAdminSectionInput) (*domain.Section, error) {
	organizerID, err := adminOrganizerScope(input.AdminUser)
	if err != nil {
		return nil, err
	}
	if input.EventID == 0 || input.SectionID == 0 {
		return nil, ErrInvalidAdminInput
	}
	if input.ExpectedVersion <= 0 {
		return nil, ErrInvalidAdminInput
	}

	if _, err := s.AdminEventRepo.FindAdminEventByID(ctx, input.EventID, organizerID); err != nil {
		return nil, err
	}
	sections, err := s.AdminEventRepo.ListAdminEventSections(ctx, input.EventID, organizerID)
	if err != nil {
		return nil, err
	}

	var section *domain.Section
	for index := range sections {
		if sections[index].ID == input.SectionID {
			section = &sections[index]
			break
		}
	}
	if section == nil {
		return nil, repository.ErrSectionNotFound
	}
	if section.Version != input.ExpectedVersion {
		return nil, repository.ErrResourceVersionConflict
	}

	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return nil, ErrInvalidAdminInput
		}
		section.Name = name
	}
	if input.Price != nil {
		if *input.Price < 0 {
			return nil, ErrInvalidAdminInput
		}
		section.Price = *input.Price
	}
	if input.TotalQuantity != nil {
		if *input.TotalQuantity <= 0 {
			return nil, ErrInvalidAdminInput
		}
		section.TotalQuantity = *input.TotalQuantity
	}
	if input.PurchaseLimit != nil {
		if *input.PurchaseLimit <= 0 {
			return nil, ErrInvalidAdminInput
		}
		section.PurchaseLimit = *input.PurchaseLimit
	}
	if input.Status != nil {
		if *input.Status < domain.SectionStatusActive || *input.Status > domain.SectionStatusSoldOut {
			return nil, ErrInvalidAdminInput
		}
		section.Status = *input.Status
	}
	if section.TotalQuantity < section.ReservedQuantity+section.SoldQuantity {
		return nil, ErrInvalidAdminInput
	}
	if section.PurchaseLimit > section.TotalQuantity {
		return nil, ErrInvalidAdminInput
	}

	section.UpdatedAt = time.Now()
	if err := s.AdminEventRepo.UpdateAdminEventSection(ctx, input.EventID, organizerID, section); err != nil {
		return nil, err
	}
	s.EventCache.Invalidate(ctx)
	if err := s.writeAdminAuditLog(ctx, input.AdminUser, "SECTION_UPDATE", "SECTION", section.ID, "update section", input.IPAddress, input.UserAgent); err != nil {
		return nil, err
	}
	return section, nil
}

func (s *AdminService) ListEventSections(ctx context.Context, adminUser *admindomain.AdminUser, eventID int64) ([]domain.Section, error) {
	organizerID, err := adminOrganizerScope(adminUser)
	if err != nil {
		return nil, err
	}

	return s.AdminEventRepo.ListAdminEventSections(ctx, eventID, organizerID)
}

func (s *AdminService) ListAuditLogs(ctx context.Context, input ListAdminAuditLogsInput) ([]admindomain.AdminAuditLog, error) {
	if input.AdminUser == nil {
		return nil, apperror.ErrUnauthorized
	}

	adminUserID := int64(0)
	if input.AdminUser.IsEventAdmin() {
		adminUserID = input.AdminUser.ID
	}

	return s.AdminAuditLogRepo.List(ctx, admindomain.AdminAuditLogListFilter{
		AdminUserID: adminUserID,
		Cursor: admindomain.AdminAuditLogListCursor{
			CreatedAt: input.CursorCreatedAt,
			ID:        input.CursorID,
		},
		Limit: normalizeAdminListLimit(input.Limit),
	})
}

func (s *AdminService) RevealOrderSensitive(ctx context.Context, input RevealOrderSensitiveInput) (*admindomain.AdminOrder, error) {
	if input.AdminUser == nil {
		return nil, apperror.ErrUnauthorized
	}
	if !input.AdminUser.IsSuperAdmin() {
		return nil, ErrForbidden
	}

	reason := strings.TrimSpace(input.Reason)
	if reason == "" {
		return nil, ErrInvalidAdminRevealReason
	}

	order, err := s.AdminOrderRepo.FindAdminOrderSensitiveByID(ctx, input.OrderID)
	if err != nil {
		return nil, err
	}

	auditLog := &admindomain.AdminAuditLog{
		AdminUserID: input.AdminUser.ID,
		Action:      "REVEAL_ORDER_SENSITIVE",
		TargetType:  "ORDER",
		TargetID:    input.OrderID,
		Reason:      &reason,
		IPAddress:   input.IPAddress,
		UserAgent:   input.UserAgent,
	}
	if err := s.AdminAuditLogRepo.Create(ctx, auditLog); err != nil {
		return nil, err
	}

	return order, nil
}

func (s *AdminService) writeAdminAuditLog(ctx context.Context, adminUser *admindomain.AdminUser, action string, targetType string, targetID int64, reason string, ipAddress *string, userAgent *string) error {
	if s.AdminAuditLogRepo == nil || adminUser == nil {
		return nil
	}

	return s.AdminAuditLogRepo.Create(ctx, &admindomain.AdminAuditLog{
		AdminUserID: adminUser.ID,
		Action:      action,
		TargetType:  targetType,
		TargetID:    targetID,
		Reason:      &reason,
		IPAddress:   ipAddress,
		UserAgent:   userAgent,
	})
}

func normalizeAdminListLimit(limit int) int {
	if limit <= 0 {
		return 20
	}
	if limit > 101 {
		return 101
	}
	return limit
}

func adminOrganizerScope(adminUser *admindomain.AdminUser) (*int64, error) {
	if adminUser == nil {
		return nil, apperror.ErrUnauthorized
	}

	if adminUser.IsEventAdmin() {
		if adminUser.OrganizerID == nil {
			return nil, ErrForbidden
		}
		return adminUser.OrganizerID, nil
	}

	return nil, nil
}
