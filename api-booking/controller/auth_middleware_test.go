package controller

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"buy-ticket/api-booking/conf"
	"buy-ticket/api-booking/domain"
	"buy-ticket/api-booking/repository"
	"buy-ticket/api-booking/service"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
)

type countingSessionStore struct {
	session.SessionStore
	reads int
}

func (s *countingSessionStore) Get(ctx context.Context, kind, token string) (int64, error) {
	s.reads++
	return s.SessionStore.Get(ctx, kind, token)
}

func TestUserSessionReads(t *testing.T) {
	sessions := &countingSessionStore{SessionStore: session.NewMemorySessionStore()}
	token, err := sessions.Create(context.Background(), session.SessionKindUser, 7, time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	Register(router, conf.HTTP{}, nil, newTestBookingServiceForController(testBookingControllerDeps{}), newTestPaymentServiceForController(testPaymentControllerDeps{}), sessions)

	users := repository.NewMemoryUserRepository([]*domain.User{{ID: 7, Name: "會員"}})
	authRouter := gin.New()
	registerAuthRoutes(authRouter, NewAuthController(service.NewAuthService(users), sessions, time.Hour))

	for _, tc := range []struct {
		handler http.Handler
		path    string
		token   string
		status  int
		reads   int
	}{
		{router, "/events", token, http.StatusOK, 0},
		{router, "/me/orders", "", http.StatusUnauthorized, 0},
		{router, "/me/orders", "invalid", http.StatusUnauthorized, 1},
		{router, "/me/orders", token, http.StatusOK, 1},
		{authRouter, "/me", token, http.StatusOK, 1},
	} {
		sessions.reads = 0
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		if tc.token != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookieName, Value: tc.token})
		}
		resp := httptest.NewRecorder()
		tc.handler.ServeHTTP(resp, req)
		if resp.Code != tc.status || sessions.reads != tc.reads {
			t.Errorf("%s 預期狀態碼 %d、讀取 %d 次，實際為 %d、讀取 %d 次", tc.path, tc.status, tc.reads, resp.Code, sessions.reads)
		}
	}
}
