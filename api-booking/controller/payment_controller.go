package controller

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"buy-ticket/internal/apperror"
	bookingcore "buy-ticket/internal/booking"
	"buy-ticket/internal/httpapi"

	"github.com/gin-gonic/gin"
)

const (
	idempotencyKeyHeader     = "Idempotency-Key"
	paymentIdempotencyRoute  = "POST /payments"
	startPaymentRoute        = "POST /payments/start"
	paymentIdempotencyMaxLen = 255
)

// PaymentController 處理付款、付款查詢與金流回呼。
type PaymentController struct {
	PaymentService *bookingcore.PaymentService
}

// NewPaymentController 建立付款控制器。
func NewPaymentController(payments *bookingcore.PaymentService) *PaymentController {
	return &PaymentController{PaymentService: payments}
}

// ListUserPayments godoc
// @Summary List my payments
// @Description List payments for the current authenticated user.
// @Tags payments
// @Produce json
// @Success 200 {array} PaymentResponse
// @Failure 401 {object} httpapi.ErrorResponse
// @Router /me/payments [get]
func (c *PaymentController) ListUserPayments(ctx *gin.Context) {
	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}

	payments, err := c.PaymentService.ListPaymentsByUserID(ctx.Request.Context(), userID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	response := make([]PaymentResponse, 0, len(payments))
	for _, payment := range payments {
		response = append(response, newPaymentResponse(&payment))
	}

	ctx.JSON(http.StatusOK, response)
}

// GetPaymentByPaymentNo godoc
// @Summary 依付款編號查詢付款
// @Description 依照 payment_no 取得付款資料
// @Tags payments
// @Produce json
// @Param paymentNo path string true "付款編號"
// @Success 200 {object} PaymentResponse
// @Failure 404 {object} httpapi.ErrorResponse
// @Router /payments/{paymentNo} [get]
func (c *PaymentController) GetPaymentByPaymentNo(ctx *gin.Context) {
	payment, err := c.PaymentService.GetPaymentByPaymentNo(ctx.Request.Context(), ctx.Param("paymentNo"))
	if err != nil {
		httpapi.WriteError(ctx, http.StatusNotFound, err)
		return
	}

	ctx.JSON(http.StatusOK, newPaymentResponse(payment))
}

// PayOrder godoc
// @Summary Pay order
// @Description Pay a pending order. If Idempotency-Key is provided, retries with the same request replay the first successful payment response.
// @Tags payments
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key for safe payment retries"
// @Param request body PayOrderRequest true "Payment request"
// @Success 200 {object} PaymentResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Failure 409 {object} httpapi.ErrorResponse
// @Router /payments [post]
func (c *PaymentController) PayOrder(ctx *gin.Context) {
	var request PayOrderRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}

	order, err := c.PaymentService.GetOrder(ctx.Request.Context(), request.OrderID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}
	if order.UserID != userID {
		httpapi.WriteError(ctx, http.StatusForbidden, apperror.ErrUnauthorized)
		return
	}
	// 檢查idempotency key
	if _, ok := c.beginPayment(ctx, userID, paymentIdempotencyRoute, request); !ok {
		return
	}

	payment, err := c.PaymentService.PayOrder(ctx.Request.Context(), bookingcore.PayOrderInput{
		OrderID: request.OrderID,
		Method:  request.Method,
	})
	if err != nil {
		c.finishPaymentError(ctx, userID, paymentIdempotencyRoute, err)
		return
	}
	c.finishPayment(ctx, userID, paymentIdempotencyRoute, http.StatusOK, newPaymentResponse(payment))
}

// StartPayment godoc
// @Summary Start provider payment
// @Description Create a payment attempt for a pending order. This does not mark the order as paid.
// @Tags payments
// @Accept json
// @Produce json
// @Param Idempotency-Key header string false "Idempotency key for safe payment start retries"
// @Param request body StartPaymentRequest true "Start payment request"
// @Success 202 {object} PaymentAttemptResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Failure 403 {object} httpapi.ErrorResponse
// @Router /payments/start [post]
func (c *PaymentController) StartPayment(ctx *gin.Context) {
	var request StartPaymentRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}

	order, err := c.PaymentService.GetOrder(ctx.Request.Context(), request.OrderID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}
	if order.UserID != userID {
		httpapi.WriteError(ctx, http.StatusForbidden, apperror.ErrUnauthorized)
		return
	}

	requestPayload, ok := c.beginPayment(ctx, userID, startPaymentRoute, request)
	if !ok {
		return
	}
	// 開始一次支付流程
	attempt, err := c.PaymentService.StartMockPaymentAttempt(ctx.Request.Context(), bookingcore.CreatePaymentAttemptInput{
		OrderID:        request.OrderID,
		IdempotencyKey: ctx.GetHeader(idempotencyKeyHeader),
		Provider:       request.Provider,
		Method:         request.Method,
		RequestPayload: requestPayload,
	})
	if err != nil {
		c.finishPaymentError(ctx, userID, startPaymentRoute, err)
		return
	}

	c.finishPayment(ctx, userID, startPaymentRoute, http.StatusAccepted, newPaymentAttemptResponse(attempt))
}

// HandleECPayCallback godoc
// @Summary Handle ECPay callback
// @Description Handle ECPay callback and update payment status by MerchantTradeNo and RtnCode.
// @Tags payments
// @Accept x-www-form-urlencoded
// @Produce plain
// @Param MerchantID formData string false "Merchant ID"
// @Param MerchantTradeNo formData string true "Merchant Trade Number"
// @Param RtnCode formData string true "Return Code"
// @Param RtnMsg formData string false "Return Message"
// @Param TradeNo formData string false "Trade Number"
// @Param TradeAmt formData string false "Trade Amount"
// @Param PaymentDate formData string false "Payment Date"
// @Param PaymentType formData string false "Payment Type"
// @Success 200 {string} string "1|OK"
// @Failure 400 {object} httpapi.ErrorResponse
// @Router /payments/provider/ecpay/callback [post]
func (c *PaymentController) HandleECPayCallback(ctx *gin.Context) {
	var request ECPayCallbackRequest
	if err := ctx.ShouldBind(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	if err := c.PaymentService.HandleECPayCallback(ctx.Request.Context(), bookingcore.HandleECPayCallbackInput{
		MerchantID:           request.MerchantID,
		MerchantTradeNo:      request.MerchantTradeNo,
		RtnCode:              request.RtnCode,
		RtnMsg:               request.RtnMsg,
		TradeNo:              request.TradeNo,
		TradeAmt:             request.TradeAmt,
		PaymentDate:          request.PaymentDate,
		PaymentType:          request.PaymentType,
		PaymentTypeChargeFee: request.PaymentTypeChargeFee,
		TradeDate:            request.TradeDate,
		SimulatePaid:         request.SimulatePaid,
		CustomField1:         request.CustomField1,
		CustomField2:         request.CustomField2,
		CustomField3:         request.CustomField3,
		CustomField4:         request.CustomField4,
		CheckMacValue:        request.CheckMacValue,
		ReturnStatus:         request.ReturnStatus,
	}); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	ctx.Data(http.StatusOK, "text/plain; charset=utf-8", []byte("1|OK"))
}

// beginPayment 只讓首次取得冪等鍵的請求繼續付款，重送時直接回傳既有結果。
func (c *PaymentController) beginPayment(ctx *gin.Context, userID int64, endpoint string, request any) ([]byte, bool) {
	key := ctx.GetHeader(idempotencyKeyHeader)
	if len(key) > paymentIdempotencyMaxLen {
		httpapi.WriteError(ctx, http.StatusBadRequest, errors.New("idempotency key is too long"))
		return nil, false
	}
	payload, err := json.Marshal(request)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return nil, false
	}
	if key == "" {
		return payload, true
	}

	sum := sha256.Sum256(payload)
	record, replay, err := c.PaymentService.BeginPaymentIdempotency(ctx.Request.Context(), bookingcore.BeginIdempotencyInput{
		UserID: userID, Endpoint: endpoint, Key: key, RequestHash: hex.EncodeToString(sum[:]),
	})
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, bookingcore.ErrIdempotencyConflict) || errors.Is(err, bookingcore.ErrIdempotencyInProgress) {
			status = http.StatusConflict
		}
		httpapi.WriteError(ctx, status, err)
		return nil, false
	}
	if replay {
		ctx.Data(*record.ResponseStatus, "application/json; charset=utf-8", record.ResponseBody)
		return nil, false
	}
	return payload, true
}

func (c *PaymentController) finishPaymentError(ctx *gin.Context, userID int64, endpoint string, err error) {
	status := http.StatusBadRequest
	c.finishPayment(ctx, userID, endpoint, status, httpapi.ErrorBody(ctx, status, err))
}

func (c *PaymentController) finishPayment(ctx *gin.Context, userID int64, endpoint string, status int, response any) {
	key := ctx.GetHeader(idempotencyKeyHeader)
	if key == "" {
		ctx.JSON(status, response)
		return
	}
	body, err := json.Marshal(response)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusInternalServerError, err)
		return
	}
	// 即使前端在付款後斷線，仍給資料庫有限時間保存回應。
	saveCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx.Request.Context()), 3*time.Second)
	defer cancel()
	if err := c.PaymentService.CompletePaymentIdempotency(saveCtx, userID, key, endpoint, status, body, time.Now()); err != nil {
		httpapi.WriteError(ctx, http.StatusInternalServerError, err)
		return
	}
	ctx.Data(status, "application/json; charset=utf-8", body)
}
