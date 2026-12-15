package repository

import (
	"context"
	"errors"
	"fmt"

	admindomain "buy-ticket/api-bgmanage/domain"
	db "buy-ticket/db/sqlc"
	"buy-ticket/internal/domain"
	shared "buy-ticket/internal/repository"

	"github.com/jackc/pgx/v5"
)

type PostgresAdminUserRepository struct {
	queries *db.Queries
}

type PostgresOrganizerRepository struct {
	queries *db.Queries
}

type PostgresAdminAuditLogRepository struct {
	queries *db.Queries
}

func NewPostgresAdminUserRepository(queries *db.Queries) *PostgresAdminUserRepository {
	return &PostgresAdminUserRepository{queries: queries}
}

func NewPostgresOrganizerRepository(queries *db.Queries) *PostgresOrganizerRepository {
	return &PostgresOrganizerRepository{queries: queries}
}

func NewPostgresAdminAuditLogRepository(queries *db.Queries) *PostgresAdminAuditLogRepository {
	return &PostgresAdminAuditLogRepository{queries: queries}
}

func (r *PostgresAdminUserRepository) FindByID(ctx context.Context, adminUserID int64) (*admindomain.AdminUser, error) {
	record, err := r.queries.GetAdminUserByID(ctx, adminUserID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAdminUserNotFound
		}
		return nil, err
	}

	return toDomainAdminUserFromGetAdminUserByID(record), nil
}

func (r *PostgresAdminUserRepository) FindByEmail(ctx context.Context, email string) (*admindomain.AdminUser, error) {
	record, err := r.queries.GetAdminUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAdminUserNotFound
		}
		return nil, err
	}

	return toDomainAdminUserFromGetAdminUserByEmail(record), nil
}

func (r *PostgresAdminUserRepository) List(ctx context.Context) ([]admindomain.AdminUser, error) {
	records, err := r.queries.ListAdminUsers(ctx)
	if err != nil {
		return nil, err
	}

	adminUsers := make([]admindomain.AdminUser, 0, len(records))
	for _, record := range records {
		adminUsers = append(adminUsers, *toDomainAdminUserFromListAdminUsers(record))
	}

	return adminUsers, nil
}

func (r *PostgresAdminUserRepository) Save(ctx context.Context, adminUser *admindomain.AdminUser) error {
	if adminUser.ID != 0 {
		record, err := r.queries.UpdateAdminUser(ctx, db.UpdateAdminUserParams{
			ID:           adminUser.ID,
			OrganizerID:  shared.NullableInt8(adminUser.OrganizerID),
			Name:         adminUser.Name,
			Email:        adminUser.Email,
			PasswordHash: adminUser.PasswordHash,
			Role:         string(adminUser.Role),
			Status:       int16(adminUser.Status),
			UpdatedAt:    shared.Timestamp(adminUser.UpdatedAt),
			Version:      adminUser.Version,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return shared.ErrResourceVersionConflict
			}
			return err
		}

		*adminUser = *toDomainAdminUserFromUpdateAdminUser(record)
		return nil
	}

	record, err := r.queries.CreateAdminUser(ctx, db.CreateAdminUserParams{
		OrganizerID:  shared.NullableInt8(adminUser.OrganizerID),
		Name:         adminUser.Name,
		Email:        adminUser.Email,
		PasswordHash: adminUser.PasswordHash,
		Role:         string(adminUser.Role),
		Status:       int16(adminUser.Status),
	})
	if err != nil {
		return err
	}

	*adminUser = *toDomainAdminUserFromCreateAdminUser(record)
	return nil
}

func (r *PostgresOrganizerRepository) FindByID(ctx context.Context, organizerID int64) (*domain.Organizer, error) {
	record, err := r.queries.GetOrganizerByID(ctx, organizerID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrganizerNotFound
		}
		return nil, err
	}

	return toDomainOrganizerFromGetOrganizerByID(record), nil
}

func (r *PostgresOrganizerRepository) List(ctx context.Context) ([]domain.Organizer, error) {
	records, err := r.queries.ListOrganizers(ctx)
	if err != nil {
		return nil, err
	}

	organizers := make([]domain.Organizer, 0, len(records))
	for _, record := range records {
		organizers = append(organizers, *toDomainOrganizerFromListOrganizers(record))
	}

	return organizers, nil
}

func (r *PostgresOrganizerRepository) Save(ctx context.Context, organizer *domain.Organizer) error {
	if organizer.ID != 0 {
		record, err := r.queries.UpdateOrganizer(ctx, db.UpdateOrganizerParams{
			ID:        organizer.ID,
			Name:      organizer.Name,
			Status:    int16(organizer.Status),
			UpdatedAt: shared.Timestamp(organizer.UpdatedAt),
			Version:   organizer.Version,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return shared.ErrResourceVersionConflict
			}
			return err
		}

		*organizer = *toDomainOrganizerFromUpdateOrganizer(record)
		return nil
	}

	record, err := r.queries.CreateOrganizer(ctx, db.CreateOrganizerParams{
		Name:   organizer.Name,
		Status: int16(organizer.Status),
	})
	if err != nil {
		return err
	}

	*organizer = *toDomainOrganizerFromCreateOrganizer(record)
	return nil
}

func (r *PostgresAdminAuditLogRepository) Create(ctx context.Context, log *admindomain.AdminAuditLog) error {
	record, err := r.queries.CreateAdminAuditLog(ctx, db.CreateAdminAuditLogParams{
		AdminUserID: log.AdminUserID,
		Action:      log.Action,
		TargetType:  log.TargetType,
		TargetID:    log.TargetID,
		Reason:      shared.NullableText(log.Reason),
		IpAddress:   shared.NullableText(log.IPAddress),
		UserAgent:   shared.NullableText(log.UserAgent),
	})
	if err != nil {
		return err
	}

	*log = *toDomainAdminAuditLogFromCreateAdminAuditLog(record)
	return nil
}

func (r *PostgresAdminAuditLogRepository) List(ctx context.Context, filter admindomain.AdminAuditLogListFilter) ([]admindomain.AdminAuditLog, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}

	records, err := r.queries.ListAdminAuditLogs(ctx, db.ListAdminAuditLogsParams{
		AdminUserID:     filter.AdminUserID,
		CursorCreatedAt: shared.NullableTimestamp(filter.Cursor.CreatedAt),
		CursorID:        filter.Cursor.ID,
		PageLimit:       int32(limit),
	})
	if err != nil {
		return nil, err
	}

	logs := make([]admindomain.AdminAuditLog, 0, len(records))
	for _, record := range records {
		logs = append(logs, *toDomainAdminAuditLogFromListAdminAuditLogs(record))
	}

	return logs, nil
}

func toDomainOrganizerFromGetOrganizerByID(record db.GetOrganizerByIDRow) *domain.Organizer {
	return &domain.Organizer{
		ID:        record.ID,
		Name:      record.Name,
		Status:    domain.OrganizerStatus(record.Status),
		Version:   record.Version,
		CreatedAt: record.CreatedAt.Time,
		UpdatedAt: record.UpdatedAt.Time,
	}
}

func toDomainOrganizerFromListOrganizers(record db.ListOrganizersRow) *domain.Organizer {
	return &domain.Organizer{
		ID:        record.ID,
		Name:      record.Name,
		Status:    domain.OrganizerStatus(record.Status),
		Version:   record.Version,
		CreatedAt: record.CreatedAt.Time,
		UpdatedAt: record.UpdatedAt.Time,
	}
}

func toDomainOrganizerFromCreateOrganizer(record db.CreateOrganizerRow) *domain.Organizer {
	return &domain.Organizer{
		ID:        record.ID,
		Name:      record.Name,
		Status:    domain.OrganizerStatus(record.Status),
		Version:   record.Version,
		CreatedAt: record.CreatedAt.Time,
		UpdatedAt: record.UpdatedAt.Time,
	}
}

func toDomainOrganizerFromUpdateOrganizer(record db.UpdateOrganizerRow) *domain.Organizer {
	return &domain.Organizer{
		ID:        record.ID,
		Name:      record.Name,
		Status:    domain.OrganizerStatus(record.Status),
		Version:   record.Version,
		CreatedAt: record.CreatedAt.Time,
		UpdatedAt: record.UpdatedAt.Time,
	}
}

func toDomainAdminUserFromGetAdminUserByID(record db.GetAdminUserByIDRow) *admindomain.AdminUser {
	adminUser := &admindomain.AdminUser{
		ID:           record.ID,
		Name:         record.Name,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		Role:         admindomain.AdminRole(record.Role),
		Status:       admindomain.AdminUserStatus(record.Status),
		Version:      record.Version,
		CreatedAt:    record.CreatedAt.Time,
		UpdatedAt:    record.UpdatedAt.Time,
	}
	if record.OrganizerID.Valid {
		organizerID := record.OrganizerID.Int64
		adminUser.OrganizerID = &organizerID
	}
	return adminUser
}

func toDomainAdminUserFromGetAdminUserByEmail(record db.GetAdminUserByEmailRow) *admindomain.AdminUser {
	adminUser := &admindomain.AdminUser{
		ID:           record.ID,
		Name:         record.Name,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		Role:         admindomain.AdminRole(record.Role),
		Status:       admindomain.AdminUserStatus(record.Status),
		Version:      record.Version,
		CreatedAt:    record.CreatedAt.Time,
		UpdatedAt:    record.UpdatedAt.Time,
	}
	if record.OrganizerID.Valid {
		organizerID := record.OrganizerID.Int64
		adminUser.OrganizerID = &organizerID
	}
	return adminUser
}

func toDomainAdminUserFromListAdminUsers(record db.ListAdminUsersRow) *admindomain.AdminUser {
	adminUser := &admindomain.AdminUser{
		ID:           record.ID,
		Name:         record.Name,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		Role:         admindomain.AdminRole(record.Role),
		Status:       admindomain.AdminUserStatus(record.Status),
		Version:      record.Version,
		CreatedAt:    record.CreatedAt.Time,
		UpdatedAt:    record.UpdatedAt.Time,
	}
	if record.OrganizerID.Valid {
		organizerID := record.OrganizerID.Int64
		adminUser.OrganizerID = &organizerID
	}
	return adminUser
}

func toDomainAdminUserFromCreateAdminUser(record db.CreateAdminUserRow) *admindomain.AdminUser {
	adminUser := &admindomain.AdminUser{
		ID:           record.ID,
		Name:         record.Name,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		Role:         admindomain.AdminRole(record.Role),
		Status:       admindomain.AdminUserStatus(record.Status),
		Version:      record.Version,
		CreatedAt:    record.CreatedAt.Time,
		UpdatedAt:    record.UpdatedAt.Time,
	}
	if record.OrganizerID.Valid {
		organizerID := record.OrganizerID.Int64
		adminUser.OrganizerID = &organizerID
	}
	return adminUser
}

func toDomainAdminUserFromUpdateAdminUser(record db.UpdateAdminUserRow) *admindomain.AdminUser {
	adminUser := &admindomain.AdminUser{
		ID:           record.ID,
		Name:         record.Name,
		Email:        record.Email,
		PasswordHash: record.PasswordHash,
		Role:         admindomain.AdminRole(record.Role),
		Status:       admindomain.AdminUserStatus(record.Status),
		Version:      record.Version,
		CreatedAt:    record.CreatedAt.Time,
		UpdatedAt:    record.UpdatedAt.Time,
	}
	if record.OrganizerID.Valid {
		organizerID := record.OrganizerID.Int64
		adminUser.OrganizerID = &organizerID
	}
	return adminUser
}

func toDomainAdminAuditLogFromCreateAdminAuditLog(record db.AdminAuditLog) *admindomain.AdminAuditLog {
	return toDomainAdminAuditLog(record)
}

func toDomainAdminAuditLogFromListAdminAuditLogs(record db.ListAdminAuditLogsRow) *admindomain.AdminAuditLog {
	log := &admindomain.AdminAuditLog{
		ID:          record.ID,
		AdminUserID: record.AdminUserID,
		Action:      record.Action,
		TargetType:  record.TargetType,
		TargetID:    record.TargetID,
		CreatedAt:   record.CreatedAt.Time,
	}
	if record.AdminUserName.Valid {
		adminUser := &admindomain.AdminUser{
			ID:     record.AdminUserID,
			Name:   record.AdminUserName.String,
			Email:  record.AdminUserEmail.String,
			Role:   admindomain.AdminRole(record.AdminUserRole.String),
			Status: admindomain.AdminUserStatus(record.AdminUserStatus.Int16),
		}
		log.AdminUser = adminUser
	}
	if targetName, ok := stringFromSQLValue(record.TargetName); ok {
		log.TargetName = &targetName
	}
	if record.Reason.Valid {
		reason := record.Reason.String
		log.Reason = &reason
	}
	if record.IpAddress.Valid {
		ipAddress := record.IpAddress.String
		log.IPAddress = &ipAddress
	}
	if record.UserAgent.Valid {
		userAgent := record.UserAgent.String
		log.UserAgent = &userAgent
	}
	return log
}

func toDomainAdminAuditLog(record db.AdminAuditLog) *admindomain.AdminAuditLog {
	log := &admindomain.AdminAuditLog{
		ID:          record.ID,
		AdminUserID: record.AdminUserID,
		Action:      record.Action,
		TargetType:  record.TargetType,
		TargetID:    record.TargetID,
		CreatedAt:   record.CreatedAt.Time,
	}
	if record.Reason.Valid {
		reason := record.Reason.String
		log.Reason = &reason
	}
	if record.IpAddress.Valid {
		ipAddress := record.IpAddress.String
		log.IPAddress = &ipAddress
	}
	if record.UserAgent.Valid {
		userAgent := record.UserAgent.String
		log.UserAgent = &userAgent
	}
	return log
}

func stringFromSQLValue(value interface{}) (string, bool) {
	switch typed := value.(type) {
	case nil:
		return "", false
	case string:
		return typed, typed != ""
	case []byte:
		text := string(typed)
		return text, text != ""
	default:
		text := fmt.Sprint(typed)
		return text, text != ""
	}
}
