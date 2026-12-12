package controller

import (
	"log/slog"
	"net/http"
	"net/http/pprof"

	"buy-ticket/docs"
	"buy-ticket/domain"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// RegisterRoutes attaches the HTTP middleware and routes to the router.
func RegisterRoutes(
	router gin.IRouter,
	auth *AuthController,
	adminAuth *AdminAuthController,
	admin *AdminController,
	booking *BookingController,
	pprofEnabled bool,
) {
	router.Use(RecoveryMiddleware())
	router.Use(RequestIDMiddleware())
	router.Use(RequestLoggingMiddleware())
	router.Use(AttachCurrentUser(auth.AuthService, auth.SessionStore))

	docs.SwaggerInfo.BasePath = "/"
	router.GET("/healthz", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	if pprofEnabled {
		registerPprofRoutes(router)
		slog.Info("pprof routes enabled")
	}
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	registerAuthRoutes(router, auth)
	registerAdminAuthRoutes(router, adminAuth)
	registerAdminRoutes(router, admin)
	registerBookingRoutes(router, booking)
}

func registerAuthRoutes(router gin.IRouter, c *AuthController) {
	router.POST("/auth/register", c.Register)
	router.POST("/auth/login", c.Login)

	authenticated := router.Group("/")
	authenticated.Use(AttachCurrentUser(c.AuthService, c.SessionStore), RequireAuth())
	authenticated.POST("/auth/logout", c.Logout)
	authenticated.GET("/me", c.Me)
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

func registerBookingRoutes(router gin.IRouter, c *BookingController) {
	router.GET("/sale/status", c.GetSaleStatus)
	router.GET("/queue/status/:queueToken", c.GetQueueStatus)
	router.GET("/events", c.ListEvents)
	router.GET("/events/:eventId", c.GetEvent)
	router.GET("/events/:eventId/sections", c.GetSections)
	router.GET("/events/:eventId/availability", c.GetAvailability)
	router.GET("/reservations/:reservationId", c.GetReservation)
	router.GET("/orders/:orderId", c.GetOrder)
	router.GET("/orders/order-no/:orderNo", c.GetOrderByOrderNo)
	router.GET("/payments/:paymentNo", c.GetPaymentByPaymentNo)
	router.POST("/payments/provider/ecpay/callback", c.HandleECPayCallback)

	// 以下掛在 authenticated 上的 route 都會先經過 RequireAuth()
	authenticated := router.Group("/")
	authenticated.Use(RequireAuth())
	authenticated.GET("/me/reservations", c.ListUserReservations)
	authenticated.GET("/me/orders", c.ListUserOrders)
	authenticated.GET("/me/payments", c.ListUserPayments)
	queueJoinHandlers := []gin.HandlerFunc{c.JoinQueue}
	if c.QueueJoinMaxInFlight > 0 {
		queueJoinHandlers = append([]gin.HandlerFunc{
			QueueJoinBackpressure(c.QueueJoinMaxInFlight, c.QueueJoinRetryAfter),
		}, queueJoinHandlers...)
	}
	authenticated.POST("/queue/join", queueJoinHandlers...) // 可以接多個handler  router.POST("/queue/join", RequireAuth(), QueueJoinBackpressure(...), c.JoinQueue)
	authenticated.POST("/reservations", c.ReserveTicket)
	authenticated.POST("/orders", c.CreateOrder)
	authenticated.POST("/payments", c.PayOrder)
	authenticated.POST("/payments/start", c.StartPayment)
	authenticated.POST("/reservations/expire", c.ExpireReservation)
	authenticated.POST("/reservations/cancel", c.CancelReservation)
}

func registerPprofRoutes(router gin.IRouter) {
	router.GET("/debug/pprof/", gin.WrapF(pprof.Index))
	router.GET("/debug/pprof/cmdline", gin.WrapF(pprof.Cmdline))
	router.GET("/debug/pprof/profile", gin.WrapF(pprof.Profile))
	router.GET("/debug/pprof/symbol", gin.WrapF(pprof.Symbol))
	router.POST("/debug/pprof/symbol", gin.WrapF(pprof.Symbol))
	router.GET("/debug/pprof/trace", gin.WrapF(pprof.Trace))
	router.GET("/debug/pprof/:profile", func(ctx *gin.Context) {
		pprof.Handler(ctx.Param("profile")).ServeHTTP(ctx.Writer, ctx.Request)
	})
}
