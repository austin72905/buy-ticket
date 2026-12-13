package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	bookingdomain "buy-ticket/api-booking/domain"
	bookingrepo "buy-ticket/api-booking/repository"
	bookingcore "buy-ticket/internal/booking"
	"buy-ticket/internal/domain"
	"buy-ticket/internal/repository"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
)

type testPaymentControllerDeps struct {
	SectionRepo        repository.SectionRepository
	ReservationRepo    repository.ReservationRepository
	OrderRepo          repository.OrderRepository
	PaymentRepo        repository.PaymentRepository
	PaymentAttemptRepo repository.PaymentAttemptRepository
	OutboxRepo         repository.OutboxEventRepository
	IdempotencyRepo    bookingrepo.IdempotencyRepository
}

func newTestPaymentServiceForController(deps testPaymentControllerDeps) *bookingcore.PaymentService {
	if deps.SectionRepo == nil {
		deps.SectionRepo = &fakeSectionRepositoryForController{}
	}
	if deps.ReservationRepo == nil {
		deps.ReservationRepo = &fakeReservationRepositoryForController{}
	}
	if deps.OrderRepo == nil {
		deps.OrderRepo = &fakeOrderRepositoryForController{}
	}
	if deps.PaymentRepo == nil {
		deps.PaymentRepo = &fakePaymentRepositoryForController{}
	}
	if deps.PaymentAttemptRepo == nil {
		deps.PaymentAttemptRepo = &fakePaymentAttemptRepositoryForController{}
	}
	if deps.OutboxRepo == nil {
		deps.OutboxRepo = repository.NewMemoryOutboxEventRepository()
	}
	if deps.IdempotencyRepo == nil {
		deps.IdempotencyRepo = &fakeIdempotencyRepositoryForController{
			records: map[string]*bookingdomain.IdempotencyKey{},
		}
	}

	return bookingcore.NewPaymentService(
		deps.SectionRepo,
		deps.ReservationRepo,
		deps.OrderRepo,
		deps.PaymentRepo,
		deps.PaymentAttemptRepo,
		deps.OutboxRepo,
		deps.IdempotencyRepo,
	)
}

func TestPaymentControllerHandleECPayCallback(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("成功回呼會回 1|OK", func(t *testing.T) {
		paymentService := newTestPaymentServiceForController(testPaymentControllerDeps{
			SectionRepo: &fakeSectionRepositoryForController{
				section: &domain.Section{
					ID:               2,
					EventID:          1,
					ReservedQuantity: 2,
					TotalQuantity:    10,
					Status:           domain.SectionStatusActive,
				},
			},
			ReservationRepo: &fakeReservationRepositoryForController{
				reservations: map[int64]*domain.Reservation{
					10: {
						ID:          10,
						EventID:     1,
						SectionID:   2,
						UserID:      3,
						Quantity:    2,
						UnitPrice:   1800,
						TotalAmount: 3600,
						Status:      domain.ReservationStatusHolding,
						ExpiresAt:   time.Now().Add(5 * time.Minute),
					},
				},
			},
			OrderRepo: &fakeOrderRepositoryForController{
				orders: map[int64]*domain.Order{
					20: {
						ID:            20,
						OrderNo:       "ORD-CB-HTTP-001",
						ReservationID: 10,
						UserID:        3,
						EventID:       1,
						SectionID:     2,
						Quantity:      2,
						UnitPrice:     1800,
						TotalAmount:   3600,
						Status:        domain.OrderStatusPendingPayment,
						ExpiresAt:     time.Now().Add(10 * time.Minute),
					},
				},
			},
			PaymentRepo: &fakePaymentRepositoryForController{},
			PaymentAttemptRepo: &fakePaymentAttemptRepositoryForController{
				attempts: map[int64]*domain.PaymentAttempt{
					30: {
						ID:              30,
						OrderID:         20,
						Provider:        "mock_ecpay",
						MerchantTradeNo: "MT-CB-HTTP-001",
						Method:          "credit_card",
						Amount:          3600,
						Status:          domain.PaymentAttemptStatusProcessing,
						CreatedAt:       time.Now(),
						UpdatedAt:       time.Now(),
					},
				},
			},
		})

		controller := NewPaymentController(paymentService)
		router := gin.New()
		registerPaymentRoutes(router, controller, session.NewMemorySessionStore())

		form := url.Values{}
		form.Set("MerchantTradeNo", "MT-CB-HTTP-001")
		form.Set("RtnCode", "1")
		form.Set("TradeNo", "TRADE-HTTP-001")
		form.Set("TradeAmt", "3600")
		form.Set("PaymentDate", "2026/06/11 18:30:00")
		form.Set("PaymentType", "Credit")

		req := httptest.NewRequest(http.MethodPost, "/payments/provider/ecpay/callback", bytes.NewBufferString(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)

		if resp.Code != http.StatusOK {
			t.Fatalf("預期狀態碼 200，實際為 %d", resp.Code)
		}
		if resp.Body.String() != "1|OK" {
			t.Fatalf("預期回應 1|OK，實際為 %s", resp.Body.String())
		}
	})
}

func TestPaymentControllerStartPayment(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("creates payment attempt for pending order", func(t *testing.T) {
		paymentService := newTestPaymentServiceForController(testPaymentControllerDeps{
			SectionRepo:     &fakeSectionRepositoryForController{},
			ReservationRepo: &fakeReservationRepositoryForController{},
			OrderRepo: &fakeOrderRepositoryForController{
				orders: map[int64]*domain.Order{
					20: {
						ID:          20,
						UserID:      3,
						TotalAmount: 3600,
						Status:      domain.OrderStatusPendingPayment,
					},
				},
			},
			PaymentRepo:        &fakePaymentRepositoryForController{},
			PaymentAttemptRepo: &fakePaymentAttemptRepositoryForController{},
		})

		controller := NewPaymentController(paymentService)
		router := gin.New()
		sessionStore := session.NewMemorySessionStore()
		sessionToken, err := sessionStore.Create(context.Background(), session.SessionKindUser, 3, time.Hour)
		if err != nil {
			t.Fatalf("create session failed: %v", err)
		}
		registerPaymentRoutes(router, controller, sessionStore)

		req := httptest.NewRequest(http.MethodPost, "/payments/start", bytes.NewBufferString(`{"order_id":20,"method":"credit_card","provider":"mock_ecpay"}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "pay-key-controller-001")
		req.AddCookie(&http.Cookie{
			Name:  "buy_ticket_session",
			Value: sessionToken,
		})
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)

		if resp.Code != http.StatusAccepted {
			t.Fatalf("expected status 202, got %d", resp.Code)
		}

		var response PaymentAttemptResponse
		if err := json.Unmarshal(resp.Body.Bytes(), &response); err != nil {
			t.Fatalf("expected JSON response: %v", err)
		}
		if response.OrderID != 20 {
			t.Fatalf("expected order_id=20, got %d", response.OrderID)
		}
		if response.Status != "TIMEOUT" {
			t.Fatalf("expected timeout status without mock client, got %s", response.Status)
		}
		if response.MerchantTradeNo == "" {
			t.Fatal("expected merchant_trade_no")
		}
	})
}
