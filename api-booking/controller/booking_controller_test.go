package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	bookingdomain "buy-ticket/api-booking/domain"
	bookingcore "buy-ticket/internal/booking"
	"buy-ticket/internal/domain"
	"buy-ticket/internal/repository"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
)

type testBookingControllerDeps struct {
	EventRepo       repository.EventRepository
	SectionRepo     repository.SectionRepository
	ReservationRepo repository.ReservationRepository
	OrderRepo       repository.OrderRepository
}

func newTestBookingServiceForController(deps testBookingControllerDeps) *bookingcore.BookingService {
	if deps.EventRepo == nil {
		deps.EventRepo = &fakeEventRepositoryForController{}
	}
	if deps.SectionRepo == nil {
		deps.SectionRepo = &fakeSectionRepositoryForController{}
	}
	if deps.ReservationRepo == nil {
		deps.ReservationRepo = &fakeReservationRepositoryForController{}
	}
	if deps.OrderRepo == nil {
		deps.OrderRepo = &fakeOrderRepositoryForController{}
	}
	return bookingcore.NewBookingService(
		deps.EventRepo,
		deps.SectionRepo,
		deps.ReservationRepo,
		deps.OrderRepo,
	)
}

func TestBookingControllerGetQueueStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("查得到 queue token 時應回傳 200", func(t *testing.T) {
		now := time.Now()
		bookingService := newTestBookingServiceForController(testBookingControllerDeps{})
		bookingService.SaveQueueStatus(bookingcore.QueueStatusSnapshot{
			QueueToken:           "qt_001",
			QueueSequence:        1,
			Status:               bookingcore.QueueStatusWaiting,
			EventID:              1,
			UserID:               2,
			QueuePosition:        10,
			AheadCount:           9,
			EstimatedWaitSeconds: 60,
			JoinedAt:             now.Add(-time.Minute),
			ExpiredAt:            now.Add(29 * time.Minute),
			UpdatedAt:            now,
		})

		controller := NewBookingController(bookingService)
		router := gin.New()
		registerBookingRoutes(router, controller, session.NewMemorySessionStore())

		req := httptest.NewRequest(http.MethodGet, "/queue/status/qt_001", nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)

		if resp.Code != http.StatusOK {
			t.Fatalf("預期狀態碼 200，實際為 %d", resp.Code)
		}

		var body QueueStatusResponse
		if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
			t.Fatalf("預期回傳合法 JSON，但解析失敗: %v", err)
		}
		if body.Status != "WAITING" {
			t.Fatalf("expected status WAITING, got %s", body.Status)
		}
		if body.QueueToken != "qt_001" {
			t.Fatalf("預期 queue_token=qt_001，實際為 %s", body.QueueToken)
		}
	})

	t.Run("查不到 queue token 時應回傳 404", func(t *testing.T) {
		controller := NewBookingController(newTestBookingServiceForController(testBookingControllerDeps{}))
		router := gin.New()
		registerBookingRoutes(router, controller, session.NewMemorySessionStore())

		req := httptest.NewRequest(http.MethodGet, "/queue/status/qt_not_found", nil)
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)

		if resp.Code != http.StatusNotFound {
			t.Fatalf("預期狀態碼 404，實際為 %d", resp.Code)
		}
	})
}

func TestBookingControllerJoinQueue(t *testing.T) {
	gin.SetMode(gin.TestMode)

	t.Run("加入排隊成功時應回傳 201", func(t *testing.T) {
		now := time.Now()
		bookingService := newTestBookingServiceForController(testBookingControllerDeps{
			EventRepo: &fakeEventRepositoryForController{
				eventID:     1,
				saleStartAt: now.Add(-time.Hour),
				saleEndAt:   now.Add(time.Hour),
			},
		})

		controller := NewBookingController(bookingService)
		router := gin.New()
		sessionStore := session.NewMemorySessionStore()
		sessionToken, err := sessionStore.Create(context.Background(), session.SessionKindUser, 1, time.Hour)
		if err != nil {
			t.Fatalf("create session failed: %v", err)
		}
		registerBookingRoutes(router, controller, sessionStore)

		body := `{"event_id":1,"client_id":"web-device-001","request_id":"req-001","channel":"web"}`
		req := httptest.NewRequest(http.MethodPost, "/queue/join", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{
			Name:  "buy_ticket_session",
			Value: sessionToken,
		})
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)

		if resp.Code != http.StatusCreated {
			t.Fatalf("預期狀態碼 201，實際為 %d", resp.Code)
		}

		var response JoinQueueResponse
		if err := json.Unmarshal(resp.Body.Bytes(), &response); err != nil {
			t.Fatalf("預期回傳合法 JSON，但解析失敗: %v", err)
		}
		if response.Status != "WAITING" {
			t.Fatalf("expected status WAITING, got %s", response.Status)
		}
		if response.QueueToken == "" {
			t.Fatal("預期回傳 queue token")
		}
	})
}

type fakeEventRepositoryForController struct {
	eventID     int64
	saleStartAt time.Time
	saleEndAt   time.Time
}

func (f *fakeEventRepositoryForController) FindByID(ctx context.Context, eventID int64) (*domain.Event, error) {
	if eventID != f.eventID {
		return nil, errors.New("event not found")
	}

	return &domain.Event{
		ID:          f.eventID,
		Status:      domain.EventStatusOnSale,
		SaleStartAt: f.saleStartAt,
		SaleEndAt:   f.saleEndAt,
	}, nil
}

func (f *fakeEventRepositoryForController) List(ctx context.Context) ([]domain.Event, error) {
	return []domain.Event{}, nil
}

type fakeSectionRepositoryForController struct {
	section *domain.Section
}

func (f *fakeSectionRepositoryForController) FindByEventAndID(ctx context.Context, eventID, sectionID int64) (*domain.Section, error) {
	if f.section == nil || f.section.EventID != eventID || f.section.ID != sectionID {
		return nil, errors.New("section not found")
	}
	return f.section, nil
}

func (f *fakeSectionRepositoryForController) ListAll(ctx context.Context) ([]domain.Section, error) {
	if f.section == nil {
		return []domain.Section{}, nil
	}
	return []domain.Section{*f.section}, nil
}

func (f *fakeSectionRepositoryForController) ListByEventID(ctx context.Context, eventID int64) ([]domain.Section, error) {
	return []domain.Section{}, nil
}

func (f *fakeSectionRepositoryForController) ReserveInventory(ctx context.Context, eventID, sectionID int64, quantity int, now time.Time) (*domain.Section, error) {
	section, err := f.FindByEventAndID(ctx, eventID, sectionID)
	if err != nil {
		return nil, err
	}
	if !section.Reserve(quantity) {
		return nil, errors.New("section cannot reserve requested quantity")
	}
	section.UpdatedAt = now
	return section, nil
}

func (f *fakeSectionRepositoryForController) ReleaseInventory(ctx context.Context, eventID, sectionID int64, quantity int, now time.Time) (*domain.Section, error) {
	section, err := f.FindByEventAndID(ctx, eventID, sectionID)
	if err != nil {
		return nil, err
	}
	if !section.Release(quantity) {
		return nil, errors.New("section cannot release requested quantity")
	}
	section.UpdatedAt = now
	return section, nil
}

func (f *fakeSectionRepositoryForController) ConfirmSale(ctx context.Context, eventID, sectionID int64, quantity int, now time.Time) (*domain.Section, error) {
	section, err := f.FindByEventAndID(ctx, eventID, sectionID)
	if err != nil {
		return nil, err
	}
	if !section.ConfirmSale(quantity) {
		return nil, errors.New("section cannot confirm requested quantity")
	}
	section.UpdatedAt = now
	return section, nil
}

func (f *fakeSectionRepositoryForController) Save(ctx context.Context, section *domain.Section) error {
	f.section = section
	return nil
}

func (r *fakeReservationRepositoryForController) ListExpiredHolding(ctx context.Context, now time.Time, limit int) ([]domain.Reservation, error) {
	var result []domain.Reservation
	for _, item := range r.reservations {
		if item.Status == domain.ReservationStatusHolding && !item.ExpiresAt.IsZero() && !item.ExpiresAt.After(now) {
			result = append(result, *item)
		}
	}
	if limit > 0 && len(result) > limit {
		result = result[:limit]
	}
	return result, nil
}

func (r *fakeOrderRepositoryForController) HasOrderForReservation(ctx context.Context, reservationID int64) (bool, error) {
	for _, order := range r.orders {
		if order.ReservationID == reservationID {
			return true, nil
		}
	}
	return false, nil
}

type fakeReservationRepositoryForController struct {
	reservations map[int64]*domain.Reservation
}

func (f *fakeReservationRepositoryForController) FindByID(ctx context.Context, reservationID int64) (*domain.Reservation, error) {
	reservation, ok := f.reservations[reservationID]
	if !ok {
		return nil, errors.New("reservation not found")
	}
	return reservation, nil
}

func (f *fakeReservationRepositoryForController) ListByUserID(ctx context.Context, userID int64) ([]domain.Reservation, error) {
	return []domain.Reservation{}, nil
}

func (f *fakeReservationRepositoryForController) FindActiveByUserAndEvent(ctx context.Context, userID, eventID int64, now time.Time) (*domain.Reservation, error) {
	return nil, repository.ErrReservationNotFound
}

func (f *fakeReservationRepositoryForController) CreateFromEventSection(ctx context.Context, reservation *domain.Reservation, event *domain.Event, section *domain.Section) error {
	if reservation.EventID != event.ID || reservation.EventID != section.EventID || reservation.SectionID != section.ID {
		return repository.ErrReservationSnapshotMismatch
	}

	return f.Save(ctx, reservation)
}

func (f *fakeReservationRepositoryForController) Save(ctx context.Context, reservation *domain.Reservation) error {
	f.reservations[reservation.ID] = reservation
	return nil
}

type fakeOrderRepositoryForController struct {
	orders map[int64]*domain.Order
}

func (f *fakeOrderRepositoryForController) FindByID(ctx context.Context, orderID int64) (*domain.Order, error) {
	order, ok := f.orders[orderID]
	if !ok {
		return nil, errors.New("order not found")
	}
	return order, nil
}

func (f *fakeOrderRepositoryForController) FindByOrderNo(ctx context.Context, orderNo string) (*domain.Order, error) {
	for _, order := range f.orders {
		if order.OrderNo == orderNo {
			return order, nil
		}
	}
	return nil, errors.New("order not found")
}

func (f *fakeOrderRepositoryForController) ListExpiredPending(ctx context.Context, now time.Time, limit int) ([]domain.Order, error) {
	return []domain.Order{}, nil
}

func (f *fakeOrderRepositoryForController) ListByUserID(ctx context.Context, userID int64) ([]domain.Order, error) {
	return []domain.Order{}, nil
}

func (f *fakeOrderRepositoryForController) CreateFromReservation(ctx context.Context, order *domain.Order, reservation *domain.Reservation) error {
	if order.ReservationID != reservation.ID {
		return repository.ErrOrderReservationMismatch
	}

	return f.Save(ctx, order)
}

func (f *fakeOrderRepositoryForController) Save(ctx context.Context, order *domain.Order) error {
	f.orders[order.ID] = order
	return nil
}

type fakePaymentRepositoryForController struct {
	payments map[int64]*domain.Payment
	nextID   int64
}

func (f *fakePaymentRepositoryForController) FindByPaymentNo(ctx context.Context, paymentNo string) (*domain.Payment, error) {
	for _, payment := range f.payments {
		if payment.PaymentNo == paymentNo {
			return payment, nil
		}
	}
	return nil, repository.ErrPaymentNotFound
}

func (f *fakePaymentRepositoryForController) ListByUserID(ctx context.Context, userID int64) ([]domain.Payment, error) {
	return []domain.Payment{}, nil
}

func (f *fakePaymentRepositoryForController) CreateFromOrder(ctx context.Context, payment *domain.Payment, order *domain.Order) error {
	if payment.OrderID != order.ID {
		return repository.ErrPaymentOrderMismatch
	}

	return f.Save(ctx, payment)
}

func (f *fakePaymentRepositoryForController) Save(ctx context.Context, payment *domain.Payment) error {
	if f.payments == nil {
		f.payments = map[int64]*domain.Payment{}
	}
	if payment.ID == 0 {
		f.nextID++
		payment.ID = f.nextID
	}
	f.payments[payment.ID] = payment
	return nil
}

type fakePaymentAttemptRepositoryForController struct {
	attempts map[int64]*domain.PaymentAttempt
	nextID   int64
}

func (f *fakePaymentAttemptRepositoryForController) FindByMerchantTradeNo(ctx context.Context, merchantTradeNo string) (*domain.PaymentAttempt, error) {
	for _, attempt := range f.attempts {
		if attempt.MerchantTradeNo == merchantTradeNo {
			return attempt, nil
		}
	}
	return nil, repository.ErrPaymentAttemptNotFound
}

func (f *fakePaymentAttemptRepositoryForController) ListByOrderID(ctx context.Context, orderID int64) ([]domain.PaymentAttempt, error) {
	attempts := make([]domain.PaymentAttempt, 0)
	for _, attempt := range f.attempts {
		if attempt.OrderID == orderID {
			attempts = append(attempts, *attempt)
		}
	}
	return attempts, nil
}

func (f *fakePaymentAttemptRepositoryForController) ListReconcileCandidates(ctx context.Context, now time.Time, cutoff time.Time, limit int, maxAttempts int) ([]domain.PaymentAttempt, error) {
	attempts := make([]domain.PaymentAttempt, 0)
	for _, attempt := range f.attempts {
		if attempt.Status != domain.PaymentAttemptStatusProcessing && attempt.Status != domain.PaymentAttemptStatusTimeout {
			continue
		}
		if attempt.CreatedAt.After(cutoff) {
			continue
		}
		attempts = append(attempts, *attempt)
	}
	return attempts, nil
}

func (f *fakePaymentAttemptRepositoryForController) Save(ctx context.Context, attempt *domain.PaymentAttempt) error {
	if f.attempts == nil {
		f.attempts = map[int64]*domain.PaymentAttempt{}
	}
	if attempt.ID == 0 {
		f.nextID++
		attempt.ID = f.nextID
	}
	f.attempts[attempt.ID] = attempt
	return nil
}

type fakeIdempotencyRepositoryForController struct {
	nextID  int64
	records map[string]*bookingdomain.IdempotencyKey
}

func (f *fakeIdempotencyRepositoryForController) FindByKeyAndEndpoint(ctx context.Context, userID int64, key, endpoint string) (*bookingdomain.IdempotencyKey, error) {
	record, ok := f.records[fmt.Sprintf("%d:%s:%s", userID, endpoint, key)]
	if !ok {
		return nil, repository.ErrIdempotencyKeyNotFound
	}

	cloned := *record
	return &cloned, nil
}

func (f *fakeIdempotencyRepositoryForController) Create(ctx context.Context, record *bookingdomain.IdempotencyKey) error {
	if f.records == nil {
		f.records = map[string]*bookingdomain.IdempotencyKey{}
	}
	f.nextID++
	record.ID = f.nextID

	cloned := *record
	f.records[fmt.Sprintf("%d:%s:%s", record.UserID, record.Endpoint, record.Key)] = &cloned
	return nil
}

func (f *fakeIdempotencyRepositoryForController) Complete(ctx context.Context, userID int64, key, endpoint string, status int, responseBody []byte, now time.Time) error {
	record, ok := f.records[fmt.Sprintf("%d:%s:%s", userID, endpoint, key)]
	if !ok {
		return repository.ErrIdempotencyKeyNotFound
	}

	record.Status = bookingdomain.IdempotencyStatusCompleted
	record.ResponseStatus = &status
	record.ResponseBody = responseBody
	record.LockedUntil = nil
	record.UpdatedAt = now
	return nil
}
