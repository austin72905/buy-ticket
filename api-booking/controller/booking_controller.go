package controller

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"buy-ticket/internal/apperror"
	bookingcore "buy-ticket/internal/booking"
	"buy-ticket/internal/httpapi"

	"github.com/gin-gonic/gin"
)

type BookingController struct {
	BookingService       *bookingcore.BookingService
	QueueJoinMaxInFlight int
	QueueJoinRetryAfter  time.Duration
}

func NewBookingController(bookingService *bookingcore.BookingService) *BookingController {
	return &BookingController{
		BookingService: bookingService,
	}
}

// JoinQueue godoc
// @Summary Join queue
// @Description Join the queue for an event and return queue status.
// @Tags queue
// @Accept json
// @Produce json
// @Param request body JoinQueueRequest true "Join queue request"
// @Success 201 {object} JoinQueueResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Router /queue/join [post]
func (c *BookingController) JoinQueue(ctx *gin.Context) {
	var request JoinQueueRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}

	// 加入列隊
	status, err := c.BookingService.JoinQueue(ctx.Request.Context(), bookingcore.JoinQueueInput{
		EventID:    request.EventID,
		UserID:     userID,
		ClientID:   request.ClientID,
		RequestID:  request.RequestID,
		Channel:    request.Channel,
		AccessCode: request.AccessCode,
	}, time.Now())
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	ctx.JSON(http.StatusCreated, newJoinQueueResponse(status))
}

// GetQueueStatus godoc
// @Summary 查詢排隊狀態
// @Description 依 queue token 查詢目前排隊進度與是否已取得 purchase token
// @Tags queue
// @Produce json
// @Param queueToken path string true "Queue Token"
// @Success 200 {object} QueueStatusResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Failure 404 {object} httpapi.ErrorResponse
// @Router /queue/status/{queueToken} [get]
func (c *BookingController) GetQueueStatus(ctx *gin.Context) {

	// 有 queueToken 才可以來 確認是否可以拿到purchase token
	queueToken := ctx.Param("queueToken")
	if queueToken == "" {
		httpapi.WriteError(ctx, http.StatusBadRequest, errors.New("invalid queue token"))
		return
	}

	status, err := c.BookingService.GetQueueStatus(ctx.Request.Context(), queueToken)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	ctx.JSON(http.StatusOK, newQueueStatusResponse(status))
}

// GetSaleStatus godoc
// @Summary 查詢售票狀態
// @Description 依照 event_id 查詢活動是否開賣，以及是否可進入後續購票流程
// @Tags sale
// @Produce json
// @Param event_id query int true "活動 ID"
// @Success 200 {object} SaleStatusResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Failure 404 {object} httpapi.ErrorResponse
// @Router /sale/status [get]
func (c *BookingController) GetSaleStatus(ctx *gin.Context) {
	eventID, err := strconv.ParseInt(ctx.Query("event_id"), 10, 64)
	if err != nil || eventID <= 0 {
		httpapi.WriteError(ctx, http.StatusBadRequest, errors.New("invalid event_id"))
		return
	}

	status, svcErr := c.BookingService.GetSaleStatus(ctx.Request.Context(), eventID, time.Now())
	if svcErr != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, svcErr)
		return
	}

	ctx.JSON(http.StatusOK, newSaleStatusResponse(status))
}

// ListEvents godoc
// @Summary 查詢活動列表
// @Description 取得目前系統中的活動列表
// @Tags events
// @Produce json
// @Success 200 {array} EventResponse
// @Failure 500 {object} httpapi.ErrorResponse
// @Router /events [get]
func (c *BookingController) ListEvents(ctx *gin.Context) {
	events, err := c.BookingService.ListEvents(ctx.Request.Context())
	if err != nil {
		httpapi.WriteError(ctx, http.StatusInternalServerError, err)
		return
	}

	response := make([]EventResponse, 0, len(events))
	for _, event := range events {
		response = append(response, newEventResponse(&event))
	}

	ctx.JSON(http.StatusOK, response)
}

// GetEvent godoc
// @Summary 取得活動資訊
// @Description 依活動 ID 取得活動基本資訊
// @Tags events
// @Produce json
// @Param eventId path int true "活動 ID"
// @Success 200 {object} EventResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Failure 404 {object} httpapi.ErrorResponse
// @Router /events/{eventId} [get]
func (c *BookingController) GetEvent(ctx *gin.Context) {
	eventID, ok := httpapi.ParseInt64Param(ctx, "eventId")
	if !ok {
		return
	}

	event, err := c.BookingService.GetEvent(ctx.Request.Context(), eventID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	ctx.JSON(http.StatusOK, newEventResponse(event))
}

// GetSections godoc
// @Summary 取得活動票區
// @Description 依活動 ID 取得票區列表
// @Tags events
// @Produce json
// @Param eventId path int true "活動 ID"
// @Success 200 {array} SectionResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Failure 404 {object} httpapi.ErrorResponse
// @Router /events/{eventId}/sections [get]
func (c *BookingController) GetSections(ctx *gin.Context) {
	eventID, ok := httpapi.ParseInt64Param(ctx, "eventId")
	if !ok {
		return
	}

	sections, err := c.BookingService.GetSections(ctx.Request.Context(), eventID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	response := make([]SectionResponse, 0, len(sections))
	for _, section := range sections {
		response = append(response, newSectionResponse(section))
	}

	ctx.JSON(http.StatusOK, response)
}

// GetAvailability godoc
// @Summary 取得票區可售量
// @Description 依活動 ID 取得各票區剩餘可售量
// @Tags events
// @Produce json
// @Param eventId path int true "活動 ID"
// @Success 200 {array} SectionAvailabilityResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Failure 404 {object} httpapi.ErrorResponse
// @Router /events/{eventId}/availability [get]
func (c *BookingController) GetAvailability(ctx *gin.Context) {
	eventID, ok := httpapi.ParseInt64Param(ctx, "eventId")
	if !ok {
		return
	}

	availabilities, err := c.BookingService.GetAvailability(ctx.Request.Context(), eventID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	response := make([]SectionAvailabilityResponse, 0, len(availabilities))
	for _, availability := range availabilities {
		response = append(response, newSectionAvailabilityResponse(availability))
	}

	ctx.JSON(http.StatusOK, response)
}

// ListUserReservations godoc
// @Summary List my reservations
// @Description List reservations for the current authenticated user.
// @Tags reservations
// @Produce json
// @Success 200 {array} ReservationResponse
// @Failure 401 {object} httpapi.ErrorResponse
// @Router /me/reservations [get]
func (c *BookingController) ListUserReservations(ctx *gin.Context) {
	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}

	reservations, err := c.BookingService.ListReservationsByUserID(ctx.Request.Context(), userID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	response := make([]ReservationResponse, 0, len(reservations))
	for _, reservation := range reservations {
		response = append(response, newReservationResponse(&reservation))
	}

	ctx.JSON(http.StatusOK, response)
}

// ListUserOrders godoc
// @Summary List my orders
// @Description List orders for the current authenticated user.
// @Tags orders
// @Produce json
// @Success 200 {array} OrderResponse
// @Failure 401 {object} httpapi.ErrorResponse
// @Router /me/orders [get]
func (c *BookingController) ListUserOrders(ctx *gin.Context) {
	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}

	orders, err := c.BookingService.ListOrdersByUserID(ctx.Request.Context(), userID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	response := make([]OrderResponse, 0, len(orders))
	for _, order := range orders {
		response = append(response, newOrderResponse(&order))
	}

	ctx.JSON(http.StatusOK, response)
}

// GetReservation godoc
// @Summary 查詢 reservation
// @Description 依照 reservation ID 取得鎖票資料
// @Tags reservations
// @Produce json
// @Param reservationId path int true "reservation ID"
// @Success 200 {object} ReservationResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Failure 404 {object} httpapi.ErrorResponse
// @Router /reservations/{reservationId} [get]
func (c *BookingController) GetReservation(ctx *gin.Context) {
	reservationID, ok := httpapi.ParseInt64Param(ctx, "reservationId")
	if !ok {
		return
	}

	reservation, err := c.BookingService.GetReservation(ctx.Request.Context(), reservationID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	ctx.JSON(http.StatusOK, newReservationResponse(reservation))
}

// GetOrder godoc
// @Summary 取得訂單資訊
// @Description 依訂單 ID 取得訂單內容
// @Tags orders
// @Produce json
// @Param orderId path int true "訂單 ID"
// @Success 200 {object} OrderResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Failure 404 {object} httpapi.ErrorResponse
// @Router /orders/{orderId} [get]
func (c *BookingController) GetOrder(ctx *gin.Context) {
	orderID, ok := httpapi.ParseInt64Param(ctx, "orderId")
	if !ok {
		return
	}

	order, err := c.BookingService.GetOrder(ctx.Request.Context(), orderID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	ctx.JSON(http.StatusOK, newOrderResponse(order))
}

// GetOrderByOrderNo godoc
// @Summary 依訂單編號查詢訂單
// @Description 依照 order_no 取得訂單資料
// @Tags orders
// @Produce json
// @Param orderNo path string true "訂單編號"
// @Success 200 {object} OrderResponse
// @Failure 404 {object} httpapi.ErrorResponse
// @Router /orders/order-no/{orderNo} [get]
func (c *BookingController) GetOrderByOrderNo(ctx *gin.Context) {
	order, err := c.BookingService.GetOrderByOrderNo(ctx.Request.Context(), ctx.Param("orderNo"))
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	ctx.JSON(http.StatusOK, newOrderResponse(order))
}

// ReserveTicket godoc
// @Summary 保留票券
// @Description 建立 reservation 並保留票區數量
// @Tags reservations
// @Accept json
// @Produce json
// @Param request body ReserveTicketRequest true "保留票券請求"
// @Success 201 {object} ReservationResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Router /reservations [post]
func (c *BookingController) ReserveTicket(ctx *gin.Context) {
	var request ReserveTicketRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}
	// 選票
	reservation, err := c.BookingService.ReserveTicket(ctx.Request.Context(), bookingcore.ReserveTicketInput{
		UserID:        userID,
		EventID:       request.EventID,
		SectionID:     request.SectionID,
		Quantity:      request.Quantity,
		HoldUntil:     request.HoldUntil,
		PurchaseToken: request.PurchaseToken,
	})
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	ctx.JSON(http.StatusCreated, newReservationResponse(reservation))
}

// CreateOrder godoc
// @Summary 建立訂單
// @Description 由 reservation 建立待付款訂單
// @Tags orders
// @Accept json
// @Produce json
// @Param request body CreateOrderRequest true "建立訂單請求"
// @Success 201 {object} OrderResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Router /orders [post]
func (c *BookingController) CreateOrder(ctx *gin.Context) {
	var request CreateOrderRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}

	reservation, err := c.BookingService.GetReservation(ctx.Request.Context(), request.ReservationID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}
	if reservation.UserID != userID {
		httpapi.WriteError(ctx, http.StatusForbidden, apperror.ErrUnauthorized)
		return
	}

	order, err := c.BookingService.CreateOrder(ctx.Request.Context(), bookingcore.CreateOrderInput{
		ReservationID: request.ReservationID,
		OrderNo:       request.OrderNo,
		PurchaseToken: request.PurchaseToken,
	})
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	ctx.JSON(http.StatusCreated, newOrderResponse(order))
}

// ExpireReservation godoc
// @Summary 過期 reservation
// @Description 將 reservation 標記為 expired 並釋放保留量
// @Tags reservations
// @Accept json
// @Produce json
// @Param request body ExpireReservationRequest true "過期請求"
// @Success 200 {object} ReservationResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Router /reservations/expire [post]
func (c *BookingController) ExpireReservation(ctx *gin.Context) {
	var request ExpireReservationRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}

	reservation, err := c.BookingService.GetReservation(ctx.Request.Context(), request.ReservationID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}
	if reservation.UserID != userID {
		httpapi.WriteError(ctx, http.StatusForbidden, apperror.ErrUnauthorized)
		return
	}

	reservation, err = c.BookingService.ExpireReservation(ctx.Request.Context(), bookingcore.ExpireReservationInput{
		ReservationID: request.ReservationID,
		ExpiredAt:     request.ExpiredAt,
	})
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	ctx.JSON(http.StatusOK, newReservationResponse(reservation))
}

// CancelReservation godoc
// @Summary 取消 reservation
// @Description 主動取消 reservation 並釋放保留量
// @Tags reservations
// @Accept json
// @Produce json
// @Param request body CancelReservationRequest true "取消請求"
// @Success 200 {object} ReservationResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Router /reservations/cancel [post]
func (c *BookingController) CancelReservation(ctx *gin.Context) {
	var request CancelReservationRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}

	reservation, err := c.BookingService.GetReservation(ctx.Request.Context(), request.ReservationID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}
	if reservation.UserID != userID {
		httpapi.WriteError(ctx, http.StatusForbidden, apperror.ErrUnauthorized)
		return
	}

	reservation, err = c.BookingService.CancelReservation(ctx.Request.Context(), bookingcore.CancelReservationInput{
		ReservationID: request.ReservationID,
		CancelledAt:   request.CancelledAt,
	})
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	ctx.JSON(http.StatusOK, newReservationResponse(reservation))
}
