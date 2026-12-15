package booking

/*
付款斷路器已停用，保留原有實作和註解供日後參考。
import (
	"context"
	"errors"
	"log/slog"
	"time"

	"buy-ticket/internal/apperror"
	"github.com/sony/gobreaker/v2"
)

var ErrPaymentProviderCircuitOpen = apperror.New("PAYMENT_PROVIDER_CIRCUIT_OPEN", "payment provider circuit breaker is open")

type PaymentCircuitBreakerConfig struct {
	Enabled             bool
	ConsecutiveFailures uint32
	OpenTimeout         time.Duration
	HalfOpenMaxRequests uint32
}

type CircuitBreakerMockPaymentClient struct {
	client  MockPaymentClient
	breaker *gobreaker.CircuitBreaker[[]byte]
}

func NewCircuitBreakerMockPaymentClient(client MockPaymentClient, config PaymentCircuitBreakerConfig) MockPaymentClient {
	if client == nil || !config.Enabled {
		return client
	}
	if config.ConsecutiveFailures == 0 {
		config.ConsecutiveFailures = 5
	}
	if config.OpenTimeout <= 0 {
		config.OpenTimeout = 30 * time.Second
	}
	if config.HalfOpenMaxRequests == 0 {
		config.HalfOpenMaxRequests = 1
	}
	// 把原本的 payment client 包一層 circuit breaker
	breaker := gobreaker.NewCircuitBreaker[[]byte](gobreaker.Settings{
		Name:        "mock_payment",
		MaxRequests: config.HalfOpenMaxRequests,
		Timeout:     config.OpenTimeout,
		// 連續失敗次數達到門檻就打開 breaker。
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= config.ConsecutiveFailures
		},
		// HTTP 4xx 不算 provider 故障。因為 4xx 通常是 request 資料錯，不代表支付服務掛了。
		IsExcluded: func(err error) bool {
			var statusErr *MockPaymentHTTPStatusError
			return errors.As(err, &statusErr) && statusErr.StatusCode >= 400 && statusErr.StatusCode < 500
		},
		OnStateChange: func(name string, from gobreaker.State, to gobreaker.State) {
			slog.Info(
				"payment circuit breaker state changed",
				"name", name,
				"from", from.String(),
				"to", to.String(),
			)
		},
	})

	return &CircuitBreakerMockPaymentClient{
		client:  client,
		breaker: breaker,
	}
}

func (c *CircuitBreakerMockPaymentClient) Process(ctx context.Context, input MockPaymentProcessInput) ([]byte, error) {
	response, err := c.breaker.Execute(func() ([]byte, error) {
		return c.client.Process(ctx, input)
	})
	if errors.Is(err, gobreaker.ErrOpenState) || errors.Is(err, gobreaker.ErrTooManyRequests) {
		return nil, ErrPaymentProviderCircuitOpen
	}
	return response, err
}

func (c *CircuitBreakerMockPaymentClient) Query(ctx context.Context, input MockPaymentQueryInput) (*MockPaymentQueryResult, []byte, error) {
	queryClient, ok := c.client.(MockPaymentQueryClient)
	if !ok {
		return nil, nil, ErrPaymentProviderNotConfigured
	}
	if c.breaker.State() == gobreaker.StateOpen {
		return nil, nil, ErrPaymentProviderCircuitOpen
	}
	return queryClient.Query(ctx, input)
}

func (c *CircuitBreakerMockPaymentClient) Available() bool {
	return c.breaker.State() != gobreaker.StateOpen
}

func mockPaymentProviderAvailable(provider MockPaymentProvider) bool {
	if availability, ok := provider.Client.(interface{ Available() bool }); ok {
		return availability.Available()
	}
	return true
}
*/
