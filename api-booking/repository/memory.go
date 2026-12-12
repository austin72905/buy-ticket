package repository

import (
	"context"
	"sync"

	bookingdomain "buy-ticket/api-booking/domain"
)

type MemoryUserRepository struct {
	mu         sync.RWMutex
	users      map[int64]*bookingdomain.User
	emailIndex map[string]int64
	nextID     int64
}

func NewMemoryUserRepository(users []*bookingdomain.User) *MemoryUserRepository {
	repo := &MemoryUserRepository{
		users:      make(map[int64]*bookingdomain.User, len(users)),
		emailIndex: make(map[string]int64, len(users)),
		nextID:     1,
	}

	var maxID int64
	for _, user := range users {
		cloned := *user
		repo.users[user.ID] = &cloned
		repo.emailIndex[user.Email] = user.ID
		if user.ID > maxID {
			maxID = user.ID
		}
	}

	repo.nextID = maxID + 1
	return repo
}

func (r *MemoryUserRepository) FindByID(ctx context.Context, userID int64) (*bookingdomain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[userID]
	if !ok {
		return nil, ErrUserNotFound
	}

	cloned := *user
	return &cloned, nil
}

func (r *MemoryUserRepository) FindByEmail(ctx context.Context, email string) (*bookingdomain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	userID, ok := r.emailIndex[email]
	if !ok {
		return nil, ErrUserNotFound
	}

	user, exists := r.users[userID]
	if !exists {
		return nil, ErrUserNotFound
	}

	cloned := *user
	return &cloned, nil
}

func (r *MemoryUserRepository) Save(ctx context.Context, user *bookingdomain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	cloned := *user
	if cloned.ID == 0 {
		cloned.ID = r.nextID
		r.nextID++
		user.ID = cloned.ID
	}

	r.users[cloned.ID] = &cloned
	r.emailIndex[cloned.Email] = cloned.ID
	return nil
}
