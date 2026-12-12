package service

import (
	"buy-ticket/api-booking/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Auth 建立售票 API 使用的會員登入與註冊服務。
func Auth(pool *pgxpool.Pool) *AuthService {
	return NewAuthService(repository.Users(pool))
}
