package booking

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"buy-ticket/internal/apperror"
	"buy-ticket/log"
)

type MockPaymentClient interface {
	Process(ctx context.Context, input MockPaymentProcessInput) ([]byte, error)
}

type MockPaymentQueryClient interface {
	Query(ctx context.Context, input MockPaymentQueryInput) (*MockPaymentQueryResult, []byte, error)
}

type MockPaymentProcessInput struct {
	MerchantTradeNo string
	Amount          int64
	PayType         string
	CallbackURL     string
}

type MockPaymentQueryInput struct {
	MerchantTradeNo string
}

type MockPaymentQueryStatus string

const (
	MockPaymentQueryStatusUnknown MockPaymentQueryStatus = "UNKNOWN"
	MockPaymentQueryStatusPending MockPaymentQueryStatus = "PENDING"
	MockPaymentQueryStatusSuccess MockPaymentQueryStatus = "SUCCESS"
	MockPaymentQueryStatusFailed  MockPaymentQueryStatus = "FAILED"
)

type MockPaymentQueryResult struct {
	MerchantTradeNo string
	ProviderTradeNo string
	Amount          int64
	PaidAt          time.Time
	Method          string
	Status          MockPaymentQueryStatus
	FailureReason   string
}

type MockPaymentQueryResponse struct {
	MerchantTradeNo string `json:"merchant_trade_no"`
	ProviderTradeNo string `json:"provider_trade_no"`
	Status          string `json:"status"`
	Amount          int64  `json:"amount"`
	PaidAt          string `json:"paid_at"`
	Method          string `json:"method"`
	FailureReason   string `json:"failure_reason"`
}

var ErrPaymentProviderNotConfigured = apperror.New("PAYMENT_PROVIDER_NOT_CONFIGURED", "payment provider is not configured")

type MockPaymentHTTPStatusError struct {
	StatusCode int
	Body       []byte
}

func (e *MockPaymentHTTPStatusError) Error() string {
	return fmt.Sprintf("mock payment service returned status %d", e.StatusCode)
}

type HTTPMockPaymentClient struct {
	BaseURL    string
	HTTPClient *http.Client
}

func NewHTTPMockPaymentClient(baseURL string, timeout time.Duration) *HTTPMockPaymentClient {
	if timeout <= 0 {
		timeout = 3 * time.Second
	}

	return &HTTPMockPaymentClient{
		BaseURL: strings.TrimRight(baseURL, "/"),
		HTTPClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (c *HTTPMockPaymentClient) Process(ctx context.Context, input MockPaymentProcessInput) ([]byte, error) {
	if c == nil || c.BaseURL == "" {
		return nil, ErrMockPaymentClientNotConfigured
	}

	payload := map[string]string{
		"recordNo":    input.MerchantTradeNo,
		"amount":      strconv.FormatInt(input.Amount, 10),
		"payType":     input.PayType,
		"callbackUrl": input.CallbackURL,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/payment/process", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")
	setRequestIDHeader(ctx, request)

	response, err := c.HTTPClient.Do(request)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = response.Body.Close()
	}()

	responseBody := bytes.Buffer{}
	if _, err := responseBody.ReadFrom(response.Body); err != nil {
		return nil, err
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return responseBody.Bytes(), &MockPaymentHTTPStatusError{
			StatusCode: response.StatusCode,
			Body:       responseBody.Bytes(),
		}
	}

	return responseBody.Bytes(), nil
}

func (c *HTTPMockPaymentClient) Query(ctx context.Context, input MockPaymentQueryInput) (*MockPaymentQueryResult, []byte, error) {
	if c == nil || c.BaseURL == "" {
		return nil, nil, ErrMockPaymentClientNotConfigured
	}
	if input.MerchantTradeNo == "" {
		return nil, nil, ErrInvalidPaymentCallback
	}

	query := url.Values{}
	query.Set("recordNo", input.MerchantTradeNo)
	query.Set("merchantTradeNo", input.MerchantTradeNo)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL+"/api/payment/query?"+query.Encode(), nil)
	if err != nil {
		return nil, nil, err
	}
	setRequestIDHeader(ctx, request)

	response, err := c.HTTPClient.Do(request)
	if err != nil {
		return nil, nil, err
	}
	defer func() {
		_ = response.Body.Close()
	}()

	responseBody := bytes.Buffer{}
	if _, err := responseBody.ReadFrom(response.Body); err != nil {
		return nil, nil, err
	}

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return nil, responseBody.Bytes(), &MockPaymentHTTPStatusError{
			StatusCode: response.StatusCode,
			Body:       responseBody.Bytes(),
		}
	}

	result, err := parseMockPaymentQueryResult(responseBody.Bytes(), input.MerchantTradeNo)
	if err != nil {
		return nil, responseBody.Bytes(), err
	}
	return result, responseBody.Bytes(), nil
}

func setRequestIDHeader(ctx context.Context, request *http.Request) {
	if requestID := log.RequestIDFromContext(ctx); requestID != "" {
		request.Header.Set(log.HeaderRequestID, requestID)
	}
}

type MockPaymentProvider struct {
	Name   string
	Client MockPaymentClient
}

type MockPaymentProviderRouter struct {
	providers []MockPaymentProvider
}

func NewMockPaymentProviderRouter(providers []MockPaymentProvider) *MockPaymentProviderRouter {
	enabledProviders := make([]MockPaymentProvider, 0, len(providers))
	for _, provider := range providers {
		if provider.Name == "" || provider.Client == nil {
			continue
		}
		enabledProviders = append(enabledProviders, provider)
	}

	return &MockPaymentProviderRouter{providers: enabledProviders}
}

func (r *MockPaymentProviderRouter) Select(ctx context.Context, preferredProvider string) (MockPaymentProvider, error) {
	_ = ctx
	if r == nil || len(r.providers) == 0 {
		return MockPaymentProvider{}, ErrPaymentProviderNotConfigured
	}

	if preferredProvider != "" {
		for _, provider := range r.providers {
			if provider.Name == preferredProvider {
				return provider, nil
			}
		}
	}

	return r.providers[0], nil
}

func (r *MockPaymentProviderRouter) PrimaryClient() MockPaymentClient {
	if r == nil || len(r.providers) == 0 {
		return nil
	}
	return r.providers[0].Client
}

func (r *MockPaymentProviderRouter) SelectQueryClient(ctx context.Context, providerName string) (MockPaymentProvider, MockPaymentQueryClient, error) {
	provider, err := r.Select(ctx, providerName)
	if err != nil {
		return MockPaymentProvider{}, nil, err
	}
	queryClient, ok := provider.Client.(MockPaymentQueryClient)
	if !ok {
		return MockPaymentProvider{}, nil, ErrPaymentProviderNotConfigured
	}
	return provider, queryClient, nil
}

func parseMockPaymentQueryResult(body []byte, fallbackMerchantTradeNo string) (*MockPaymentQueryResult, error) {
	var response MockPaymentQueryResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, err
	}

	merchantTradeNo := strings.TrimSpace(response.MerchantTradeNo)
	if merchantTradeNo == "" {
		merchantTradeNo = fallbackMerchantTradeNo
	}
	method := strings.TrimSpace(response.Method)
	if method == "" {
		method = "ecpay"
	}
	result := &MockPaymentQueryResult{
		MerchantTradeNo: merchantTradeNo,
		ProviderTradeNo: strings.TrimSpace(response.ProviderTradeNo),
		Method:          method,
		Status:          normalizeMockPaymentQueryStatus(response.Status),
		Amount:          response.Amount,
		FailureReason:   strings.TrimSpace(response.FailureReason),
	}
	if paidAt, ok := parseMockPaymentPaidAt(response.PaidAt); ok {
		result.PaidAt = paidAt
	}
	return result, nil
}

func normalizeMockPaymentQueryStatus(value string) MockPaymentQueryStatus {
	switch strings.ToUpper(strings.TrimSpace(value)) {
	case "SUCCESS":
		return MockPaymentQueryStatusSuccess
	case "PENDING":
		return MockPaymentQueryStatusPending
	case "FAILED":
		return MockPaymentQueryStatusFailed
	default:
		return MockPaymentQueryStatusUnknown
	}
}

func parseMockPaymentPaidAt(value string) (time.Time, bool) {
	text := strings.TrimSpace(value)
	if text == "" {
		return time.Time{}, false
	}
	for _, layout := range []string{time.RFC3339, "2006/01/02 15:04:05", "2006-01-02 15:04:05"} {
		parsed, err := time.ParseInLocation(layout, text, time.Local)
		if err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}
