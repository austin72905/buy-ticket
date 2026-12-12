package controller

import (
	"buy-ticket/api-booking/conf"
	"buy-ticket/api-booking/service"
	bookingcore "buy-ticket/internal/booking"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Register 註冊前台會員、排隊、保留、訂單及付款路由。
func Register(router gin.IRouter, cfg conf.HTTP, pool *pgxpool.Pool, booking *bookingcore.BookingService, sessions session.SessionStore) {
	auth := NewAuthController(service.Auth(pool), sessions, cfg.SessionTTL)
	tickets := NewBookingController(booking)
	tickets.QueueJoinMaxInFlight = cfg.Admission.MaxInFlight
	tickets.QueueJoinRetryAfter = cfg.Admission.RetryAfter
	public := router.Group("/", AttachCurrentUser(auth.AuthService, auth.SessionStore))
	registerAuthRoutes(public, auth)
	registerBookingRoutes(public, tickets)
}

func registerAuthRoutes(router gin.IRouter, c *AuthController) {
	router.POST("/auth/register", c.Register)
	router.POST("/auth/login", c.Login)

	authenticated := router.Group("/")
	authenticated.Use(AttachCurrentUser(c.AuthService, c.SessionStore), RequireAuth())
	authenticated.POST("/auth/logout", c.Logout)
	authenticated.GET("/me", c.Me)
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

	// 以下路由都要求會員登入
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
	authenticated.POST("/queue/join", queueJoinHandlers...)
	authenticated.POST("/reservations", c.ReserveTicket)
	authenticated.POST("/orders", c.CreateOrder)
	authenticated.POST("/payments", c.PayOrder)
	authenticated.POST("/payments/start", c.StartPayment)
	authenticated.POST("/reservations/expire", c.ExpireReservation)
	authenticated.POST("/reservations/cancel", c.CancelReservation)
}
