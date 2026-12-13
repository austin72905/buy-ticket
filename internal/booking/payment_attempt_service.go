package booking

import (
	"context"
	"errors"
	"fmt"
	"time"

	"buy-ticket/internal/apperror"
	"buy-ticket/internal/domain"
)

var ErrPaymentAttemptRepositoryNotConfigured = errors.New("payment attempt repository is not configured")
var ErrMockPaymentClientNotConfigured = apperror.New("PAYMENT_PROVIDER_NOT_CONFIGURED", "mock payment client is not configured")

type CreatePaymentAttemptInput struct {
	OrderID        int64
	IdempotencyKey string
	Provider       string
	Method         string
	ExpiresAt      *time.Time
	RequestPayload []byte
}

func (s *PaymentService) CreatePaymentAttempt(ctx context.Context, input CreatePaymentAttemptInput) (*domain.PaymentAttempt, error) {
	provider := normalizePaymentAttemptProvider(input.Provider)
	order, err := s.OrderRepo.FindByID(ctx, input.OrderID)
	if err != nil {
		return nil, err
	}
	if order.Status != domain.OrderStatusPendingPayment {
		return nil, ErrOrderCannotBePaid
	}

	now := time.Now()
	attempt := &domain.PaymentAttempt{
		OrderID:         order.ID,
		IdempotencyKey:  optionalAttemptString(input.IdempotencyKey),
		Provider:        provider,
		MerchantTradeNo: generateMerchantTradeNo(order.ID, now),
		Method:          input.Method,
		Amount:          order.TotalAmount,
		Status:          domain.PaymentAttemptStatusProcessing,
		RequestPayload:  input.RequestPayload,
		ExpiresAt:       input.ExpiresAt,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.PaymentAttemptRepo.Save(ctx, attempt); err != nil {
		return nil, err
	}
	return attempt, nil
}

// 開始一次支付流程
func (s *PaymentService) StartMockPaymentAttempt(ctx context.Context, input CreatePaymentAttemptInput) (*domain.PaymentAttempt, error) {
	provider := normalizePaymentAttemptProvider(input.Provider)
	paymentClient := s.MockPaymentClient
	if s.MockPaymentRouter != nil {
		preferredProvider := ""
		if provider != "mock_ecpay" {
			preferredProvider = provider
		}
		selectedProvider, err := s.MockPaymentRouter.Select(ctx, preferredProvider)
		if err != nil {
			return nil, err
		}
		input.Provider = selectedProvider.Name
		paymentClient = selectedProvider.Client
	}

	attempt, err := s.CreatePaymentAttempt(ctx, input)
	if err != nil {
		return nil, err
	}

	if paymentClient == nil || s.MockPaymentCallbackURL == "" {
		if !attempt.MarkTimeout(ErrMockPaymentClientNotConfigured.Error(), nil, time.Now()) {
			return attempt, nil
		}
		return attempt, s.PaymentAttemptRepo.Save(ctx, attempt)
	}

	responsePayload, err := paymentClient.Process(ctx, MockPaymentProcessInput{
		MerchantTradeNo: attempt.MerchantTradeNo,
		Amount:          attempt.Amount,
		PayType:         "ECPAY",
		CallbackURL:     s.MockPaymentCallbackURL,
	})
	if err != nil {
		if !attempt.MarkTimeout(err.Error(), responsePayload, time.Now()) {
			return attempt, nil
		}
		return attempt, s.PaymentAttemptRepo.Save(ctx, attempt)
	}

	attempt.ResponsePayload = responsePayload
	attempt.UpdatedAt = time.Now()
	return attempt, s.PaymentAttemptRepo.Save(ctx, attempt)
}

func (s *PaymentService) GetPaymentAttemptByMerchantTradeNo(ctx context.Context, merchantTradeNo string) (*domain.PaymentAttempt, error) {
	return s.PaymentAttemptRepo.FindByMerchantTradeNo(ctx, merchantTradeNo)
}

func normalizePaymentAttemptProvider(provider string) string {
	if provider == "" {
		return "mock_ecpay"
	}
	return provider
}

func generateMerchantTradeNo(orderID int64, now time.Time) string {
	return fmt.Sprintf("ORD-%d-ATT-%s", orderID, now.UTC().Format("20060102150405-000000000"))
}

func optionalAttemptString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
