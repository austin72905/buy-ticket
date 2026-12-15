package repository

import (
	"context"
	"sort"
	"sync"

	admindomain "buy-ticket/api-bgmanage/domain"
	"buy-ticket/internal/domain"
	shared "buy-ticket/internal/repository"
)

type MemoryAdminUserRepository struct {
	mu         sync.RWMutex
	adminUsers map[int64]*admindomain.AdminUser
	emailIndex map[string]int64
	nextID     int64
}

func NewMemoryAdminUserRepository(adminUsers []*admindomain.AdminUser) *MemoryAdminUserRepository {
	repo := &MemoryAdminUserRepository{
		adminUsers: make(map[int64]*admindomain.AdminUser, len(adminUsers)),
		emailIndex: make(map[string]int64, len(adminUsers)),
		nextID:     1,
	}

	var maxID int64
	for _, adminUser := range adminUsers {
		cloned := *adminUser
		repo.adminUsers[adminUser.ID] = &cloned
		repo.emailIndex[adminUser.Email] = adminUser.ID
		if adminUser.ID > maxID {
			maxID = adminUser.ID
		}
	}

	repo.nextID = maxID + 1
	return repo
}

func (r *MemoryAdminUserRepository) FindByID(ctx context.Context, adminUserID int64) (*admindomain.AdminUser, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	adminUser, ok := r.adminUsers[adminUserID]
	if !ok {
		return nil, ErrAdminUserNotFound
	}

	cloned := *adminUser
	return &cloned, nil
}

func (r *MemoryAdminUserRepository) FindByEmail(ctx context.Context, email string) (*admindomain.AdminUser, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	adminUserID, ok := r.emailIndex[email]
	if !ok {
		return nil, ErrAdminUserNotFound
	}

	adminUser, exists := r.adminUsers[adminUserID]
	if !exists {
		return nil, ErrAdminUserNotFound
	}

	cloned := *adminUser
	return &cloned, nil
}

func (r *MemoryAdminUserRepository) List(ctx context.Context) ([]admindomain.AdminUser, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	adminUsers := make([]admindomain.AdminUser, 0, len(r.adminUsers))
	for _, adminUser := range r.adminUsers {
		cloned := *adminUser
		adminUsers = append(adminUsers, cloned)
	}

	sort.SliceStable(adminUsers, func(i, j int) bool {
		return adminUsers[i].ID < adminUsers[j].ID
	})

	return adminUsers, nil
}

func (r *MemoryAdminUserRepository) Save(ctx context.Context, adminUser *admindomain.AdminUser) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cloned := *adminUser
	if cloned.ID == 0 {
		cloned.ID = r.nextID
		r.nextID++
		if cloned.Version == 0 {
			cloned.Version = 1
		}
		adminUser.ID = cloned.ID
	} else if existing, ok := r.adminUsers[cloned.ID]; ok && existing.Email != cloned.Email {
		if existing.Version != cloned.Version {
			return shared.ErrResourceVersionConflict
		}
		cloned.Version++
		delete(r.emailIndex, existing.Email)
	} else if existing, ok := r.adminUsers[cloned.ID]; ok {
		if existing.Version != cloned.Version {
			return shared.ErrResourceVersionConflict
		}
		cloned.Version++
	}

	r.adminUsers[cloned.ID] = &cloned
	r.emailIndex[cloned.Email] = cloned.ID
	*adminUser = cloned
	return nil
}

type MemoryOrganizerRepository struct {
	mu         sync.RWMutex
	organizers map[int64]*domain.Organizer
	nextID     int64
}

func NewMemoryOrganizerRepository(organizers []*domain.Organizer) *MemoryOrganizerRepository {
	repo := &MemoryOrganizerRepository{
		organizers: make(map[int64]*domain.Organizer, len(organizers)),
		nextID:     1,
	}

	var maxID int64
	for _, organizer := range organizers {
		cloned := *organizer
		repo.organizers[organizer.ID] = &cloned
		if organizer.ID > maxID {
			maxID = organizer.ID
		}
	}

	repo.nextID = maxID + 1
	return repo
}

func (r *MemoryOrganizerRepository) FindByID(ctx context.Context, organizerID int64) (*domain.Organizer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	organizer, ok := r.organizers[organizerID]
	if !ok {
		return nil, ErrOrganizerNotFound
	}

	cloned := *organizer
	return &cloned, nil
}

func (r *MemoryOrganizerRepository) List(ctx context.Context) ([]domain.Organizer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	organizers := make([]domain.Organizer, 0, len(r.organizers))
	for _, organizer := range r.organizers {
		cloned := *organizer
		organizers = append(organizers, cloned)
	}

	sort.SliceStable(organizers, func(i, j int) bool {
		return organizers[i].ID < organizers[j].ID
	})

	return organizers, nil
}

func (r *MemoryOrganizerRepository) Save(ctx context.Context, organizer *domain.Organizer) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cloned := *organizer
	if cloned.ID == 0 {
		cloned.ID = r.nextID
		r.nextID++
		if cloned.Version == 0 {
			cloned.Version = 1
		}
		organizer.ID = cloned.ID
	} else if existing, ok := r.organizers[cloned.ID]; ok {
		if existing.Version != cloned.Version {
			return shared.ErrResourceVersionConflict
		}
		cloned.Version++
	}

	r.organizers[cloned.ID] = &cloned
	*organizer = cloned
	return nil
}

type MemoryAdminAuditLogRepository struct {
	mu     sync.RWMutex
	logs   map[int64]*admindomain.AdminAuditLog
	nextID int64
}

func NewMemoryAdminAuditLogRepository() *MemoryAdminAuditLogRepository {
	return &MemoryAdminAuditLogRepository{
		logs:   map[int64]*admindomain.AdminAuditLog{},
		nextID: 1,
	}
}

func (r *MemoryAdminAuditLogRepository) Create(ctx context.Context, log *admindomain.AdminAuditLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cloned := *log
	if cloned.ID == 0 {
		cloned.ID = r.nextID
		r.nextID++
		log.ID = cloned.ID
	}

	r.logs[cloned.ID] = &cloned
	return nil
}

func (r *MemoryAdminAuditLogRepository) List(ctx context.Context, filter admindomain.AdminAuditLogListFilter) ([]admindomain.AdminAuditLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}

	logs := make([]admindomain.AdminAuditLog, 0)
	for _, log := range r.logs {
		if filter.AdminUserID != 0 && log.AdminUserID != filter.AdminUserID {
			continue
		}
		if filter.Cursor.CreatedAt != nil {
			if log.CreatedAt.After(*filter.Cursor.CreatedAt) || log.CreatedAt.Equal(*filter.Cursor.CreatedAt) && log.ID >= filter.Cursor.ID {
				continue
			}
		}

		cloned := *log
		logs = append(logs, cloned)
	}

	sort.SliceStable(logs, func(i, j int) bool {
		if logs[i].CreatedAt.Equal(logs[j].CreatedAt) {
			return logs[i].ID > logs[j].ID
		}
		return logs[i].CreatedAt.After(logs[j].CreatedAt)
	})

	if len(logs) > limit {
		logs = logs[:limit]
	}

	return logs, nil
}
