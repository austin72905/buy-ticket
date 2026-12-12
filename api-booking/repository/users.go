package repository

import (
	db "buy-ticket/db/sqlc"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Users 建立前台會員使用的 PostgreSQL repository。
func Users(pool *pgxpool.Pool) UserRepository {
	return NewPostgresUserRepository(db.New(pool))
}
