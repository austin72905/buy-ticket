package repository

// Repositories 定義管理員、活動與訂單管理所需的資料介面。
type Repositories struct {
	Admins     AdminUserRepository
	Organizers OrganizerRepository
	Orders     AdminOrderRepository
	Events     AdminEventRepository
	AuditLogs  AdminAuditLogRepository
}
