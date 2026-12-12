package service

import "buy-ticket/api-bgmanage/repository"

// New 組裝後台的管理員登入及管理服務。
func New(repos repository.Repositories) (*AdminAuthService, *AdminService) {
	auth := NewAdminAuthService(repos.Admins)
	admin := NewAdminService(repos.Admins, repos.Organizers, repos.Orders, repos.Events, repos.AuditLogs)
	return auth, admin
}
