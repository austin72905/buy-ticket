package repository

import (
	db "buy-ticket/db/sqlc"
	shared "buy-ticket/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

// NewPostgres 建立後台管理需要的 PostgreSQL repository。
func NewPostgres(pool *pgxpool.Pool) Repositories {
	queries := db.New(pool)
	return Repositories{
		Admins:     NewPostgresAdminUserRepository(queries),
		Organizers: NewPostgresOrganizerRepository(queries),
		Orders:     shared.NewPostgresOrderRepository(queries),
		Events:     shared.NewPostgresEventRepository(queries),
		AuditLogs:  NewPostgresAdminAuditLogRepository(queries),
	}
}
