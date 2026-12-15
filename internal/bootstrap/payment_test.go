package bootstrap

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"buy-ticket/internal/booking"
	"buy-ticket/internal/conf"
)

func TestPaymentRouterKeepsPrimaryAfterFailures(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) <= 5 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	router := mockPaymentRouter(conf.PaymentConfig{Mock: conf.PaymentMockConfig{
		BaseURL: server.URL, BackupBaseURL: server.URL + "/backup",
	}})
	ctx := context.Background()
	for i := 1; i <= 6; i++ {
		provider, err := router.Select(ctx, "")
		if err != nil || provider.Name != "mock_ecpay_primary" {
			t.Fatalf("第 %d 次付款應使用主要供應商：%v", i, err)
		}
		_, err = provider.Client.Process(ctx, booking.MockPaymentProcessInput{})
		if (i <= 5) != (err != nil) {
			t.Fatalf("第 %d 次付款結果不符預期：%v", i, err)
		}
	}
	if calls.Load() != 6 {
		t.Fatalf("預期金流收到六次請求，實際為 %d 次", calls.Load())
	}
	provider, _, err := router.SelectQueryClient(ctx, "mock_ecpay_backup")
	if err != nil || provider.Name != "mock_ecpay_backup" {
		t.Fatalf("備援交易仍應能向原供應商對帳：%v", err)
	}
}
