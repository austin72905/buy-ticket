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
func Register(router gin.IRouter, cfg conf.HTTP, pool *pgxpool.Pool, booking *bookingcore.BookingService, payments *bookingcore.PaymentService, sessions session.SessionStore) {
	auth := NewAuthController(service.Auth(pool), sessions, cfg.SessionTTL)
	tickets := NewBookingController(booking)
	tickets.QueueJoinMaxInFlight = cfg.Admission.MaxInFlight
	tickets.QueueJoinRetryAfter = cfg.Admission.RetryAfter
	registerAuthRoutes(router, auth)
	registerBookingRoutes(router, tickets, sessions)
	registerPaymentRoutes(router, NewPaymentController(payments), sessions)
}

func registerAuthRoutes(router gin.IRouter, c *AuthController) {
	router.POST("/auth/register", c.Register)
	router.POST("/auth/login", c.Login)

	authenticated := router.Group("/", RequireAuth(c.SessionStore))
	authenticated.POST("/auth/logout", c.Logout)
	authenticated.GET("/me", c.Me)
}

func registerBookingRoutes(router gin.IRouter, c *BookingController, sessions session.SessionStore) {
	router.GET("/sale/status", c.GetSaleStatus)
	router.GET("/queue/status/:queueToken", c.GetQueueStatus)
	router.GET("/events", c.ListEvents)
	router.GET("/events/:eventId", c.GetEvent)
	router.GET("/events/:eventId/sections", c.GetSections)
	router.GET("/events/:eventId/availability", c.GetAvailability)
	router.GET("/reservations/:reservationId", c.GetReservation)
	router.GET("/orders/:orderId", c.GetOrder)
	router.GET("/orders/order-no/:orderNo", c.GetOrderByOrderNo)

	// 以下路由都要求會員登入
	authenticated := router.Group("/", RequireAuth(sessions))
	authenticated.GET("/me/reservations", c.ListUserReservations)
	authenticated.GET("/me/orders", c.ListUserOrders)
	queueJoinHandlers := []gin.HandlerFunc{c.JoinQueue}
	if c.QueueJoinMaxInFlight > 0 {
		queueJoinHandlers = append([]gin.HandlerFunc{
			QueueJoinBackpressure(c.QueueJoinMaxInFlight, c.QueueJoinRetryAfter),
		}, queueJoinHandlers...)
	}
	authenticated.POST("/queue/join", queueJoinHandlers...)
	authenticated.POST("/reservations", c.ReserveTicket)
	authenticated.POST("/orders", c.CreateOrder)
	authenticated.POST("/reservations/expire", c.ExpireReservation)
	authenticated.POST("/reservations/cancel", c.CancelReservation)
}

func registerPaymentRoutes(router gin.IRouter, c *PaymentController, sessions session.SessionStore) {
	router.GET("/payments/:paymentNo", c.GetPaymentByPaymentNo)
	router.POST("/payments/provider/ecpay/callback", c.HandleECPayCallback)

	authenticated := router.Group("/", RequireAuth(sessions))
	authenticated.GET("/me/payments", c.ListUserPayments)
	authenticated.POST("/payments", c.PayOrder)
	authenticated.POST("/payments/start", c.StartPayment)
}
