package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	bookingcore "buy-ticket/internal/booking"
	"buy-ticket/internal/domain"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
)

type paymentProviderSpy struct {
	calls       int
	onFirstCall func()
}

func (p *paymentProviderSpy) Process(_ context.Context, _ bookingcore.MockPaymentProcessInput) ([]byte, error) {
	p.calls++
	if p.calls == 1 {
		p.onFirstCall()
	}
	return []byte(`{"accepted":true}`), nil
}

func TestStartPaymentIdempotency(t *testing.T) {
	orders := &fakeOrderRepositoryForController{orders: map[int64]*domain.Order{
		10: {ID: 10, UserID: 1, Status: domain.OrderStatusPendingPayment, TotalAmount: 500},
		11: {ID: 11, UserID: 1, Status: domain.OrderStatusPendingPayment, TotalAmount: 600},
		12: {ID: 12, UserID: 2, Status: domain.OrderStatusPendingPayment, TotalAmount: 700},
	}}
	attempts := &fakePaymentAttemptRepositoryForController{}
	svc := newTestBookingServiceForController(testBookingControllerDeps{OrderRepo: orders, PaymentAttemptRepo: attempts})
	provider := &paymentProviderSpy{}
	svc.MockPaymentClient = provider
	svc.MockPaymentCallbackURL = "https://example.test/callback"
	sessions := session.NewMemorySessionStore()
	router := gin.New()
	registerBookingRoutes(router, NewBookingController(svc), sessions)
	send := func(userID int64, body string, want int) string {
		t.Helper()
		token, err := sessions.Create(context.Background(), session.SessionKindUser, userID, time.Hour)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, "/payments/start", strings.NewReader(body))
		req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: token})
		req.Header.Set("Idempotency-Key", "shared-key")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
		if resp.Code != want {
			t.Fatalf("預期 %d，實際 %d，回應 %s", want, resp.Code, resp.Body.String())
		}
		return resp.Body.String()
	}

	const body = `{"order_id":10,"method":"card","provider":"mock_ecpay"}`
	// 金流尚未回應時，模擬第二次請求抵達。
	provider.onFirstCall = func() {
		response := send(1, body, http.StatusConflict)
		if !strings.Contains(response, "IDEMPOTENCY_IN_PROGRESS") {
			t.Fatal(response)
		}
	}
	first := send(1, body, http.StatusAccepted)
	replay := send(1, `{"method":"card", "provider":"mock_ecpay","order_id":10}`, http.StatusAccepted)
	if first != replay || !json.Valid([]byte(first)) {
		t.Fatal("相同請求應回傳原始付款結果")
	}
	for _, changed := range []string{
		`{"order_id":11,"method":"card","provider":"mock_ecpay"}`,
		`{"order_id":10,"method":"cash","provider":"mock_ecpay"}`,
		`{"order_id":10,"method":"card","provider":"other"}`,
	} {
		if response := send(1, changed, http.StatusConflict); !strings.Contains(response, "IDEMPOTENCY_CONFLICT") {
			t.Fatal(response)
		}
	}
	send(2, body, http.StatusForbidden)
	send(2, `{"order_id":12,"method":"card"}`, http.StatusAccepted)
	if provider.calls != 2 || len(attempts.attempts) != 2 {
		t.Fatalf("兩位會員應各執行一次付款，金流呼叫 %d 次，付款紀錄 %d 筆", provider.calls, len(attempts.attempts))
	}
}
