package controller

import (
	"buy-ticket/api-bgmanage/conf"
	"buy-ticket/api-bgmanage/domain"
	"buy-ticket/api-bgmanage/repository"
	"buy-ticket/api-bgmanage/service"
	"buy-ticket/internal/eventcache"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Register 註冊管理員登入與後台管理路由。
func Register(router gin.IRouter, cfg conf.HTTP, pool *pgxpool.Pool, sessions session.SessionStore, cache *eventcache.Cache) {
	auth, admin := service.New(repository.NewPostgres(pool))
	admin.EventCache = cache
	registerAdminAuthRoutes(router, NewAdminAuthController(auth, sessions, cfg.SessionTTL))
	registerAdminRoutes(router, NewAdminController(auth, admin, sessions))
}

func registerAdminAuthRoutes(router gin.IRouter, c *AdminAuthController) {
	router.POST("/admin/auth/login", c.Login)

	authenticated := router.Group("/admin")
	authenticated.Use(AttachCurrentAdmin(c.AdminAuthService, c.SessionStore), RequireAdmin())
	authenticated.POST("/auth/logout", c.Logout)
	authenticated.GET("/me", c.Me)
}

func registerAdminRoutes(router gin.IRouter, c *AdminController) {
	admin := router.Group("/admin")
	admin.Use(AttachCurrentAdmin(c.AdminAuthService, c.SessionStore), RequireAdmin())
	admin.GET("/users", RequireAdminRole(domain.AdminRoleSuperAdmin), c.ListAdminUsers)
	admin.POST("/users", RequireAdminRole(domain.AdminRoleSuperAdmin), c.CreateAdminUser)
	admin.PATCH("/users/:adminUserId", RequireAdminRole(domain.AdminRoleSuperAdmin), c.UpdateAdminUser)
	admin.GET("/organizers", RequireAdminRole(domain.AdminRoleSuperAdmin), c.ListOrganizers)
	admin.POST("/organizers", RequireAdminRole(domain.AdminRoleSuperAdmin), c.CreateOrganizer)
	admin.PATCH("/organizers/:organizerId", RequireAdminRole(domain.AdminRoleSuperAdmin), c.UpdateOrganizer)
	admin.GET("/orders", c.ListOrders)
	admin.POST("/orders/:orderId/reveal-sensitive", RequireAdminRole(domain.AdminRoleSuperAdmin), c.RevealOrderSensitive)
	admin.GET("/events", c.ListEvents)
	admin.POST("/events", c.CreateEvent)
	admin.GET("/events/:eventId", c.GetEvent)
	admin.PATCH("/events/:eventId", c.UpdateEvent)
	admin.GET("/events/:eventId/sections", c.ListEventSections)
	admin.POST("/events/:eventId/sections", c.CreateEventSection)
	admin.PATCH("/events/:eventId/sections/:sectionId", c.UpdateEventSection)
	admin.GET("/audit-logs", c.ListAuditLogs)
}
