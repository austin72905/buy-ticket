package booking

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"buy-ticket/internal/apperror"
	"buy-ticket/internal/domain"
	"buy-ticket/internal/repository"
)

var ErrInvalidPaymentCallback = apperror.New("INVALID_PAYMENT_CALLBACK", "invalid payment callback")

type HandleECPayCallbackInput struct {
	MerchantID           string
	MerchantTradeNo      string
	RtnCode              string
	RtnMsg               string
	TradeNo              string
	TradeAmt             string
	PaymentDate          string
	PaymentType          string
	PaymentTypeChargeFee string
	TradeDate            string
	SimulatePaid         string
	CustomField1         string
	CustomField2         string
	CustomField3         string
	CustomField4         string
	CheckMacValue        string
	ReturnStatus         string
}

func (s *PaymentService) HandleECPayCallback(ctx context.Context, input HandleECPayCallbackInput) error {
	if input.MerchantTradeNo == "" || input.RtnCode == "" {
		return ErrInvalidPaymentCallback
	}

	if err := s.VerifyMockPaymentCallback(VerifyMockPaymentCallbackInput(input)); err != nil {
		return err
	}

	if input.RtnCode != "1" {
		if attempt, findErr := s.findPaymentAttemptForCallback(ctx, input.MerchantTradeNo); findErr == nil && attempt != nil {
			callbackPayload, _ := json.Marshal(input)
			if attempt.MarkFailed(input.RtnMsg, callbackPayload, time.Now()) {
				_ = s.PaymentAttemptRepo.Save(ctx, attempt)
			}
		}
		return nil
	}

	if input.TradeNo == "" || input.TradeAmt == "" {
		return ErrInvalidPaymentCallback
	}

	attempt, err := s.findPaymentAttemptForCallback(ctx, input.MerchantTradeNo)
	if err != nil {
		return err
	}
	if attempt == nil {
		return repository.ErrPaymentAttemptNotFound
	}

	amount, err := strconv.ParseInt(input.TradeAmt, 10, 64)
	if err != nil {
		return ErrInvalidPaymentCallback
	}

	paidAt, err := parseECPayPaymentTime(input.PaymentDate)
	if err != nil {
		return err
	}

	callbackPayload, _ := json.Marshal(input)
	return s.completeSuccessfulPaymentAttempt(ctx, attempt, input.TradeNo, amount, paidAt, normalizeECPayPaymentMethod(input.PaymentType), callbackPayload)
}

func (s *PaymentService) completeSuccessfulPaymentAttempt(ctx context.Context, attempt *domain.PaymentAttempt, providerTradeNo string, amount int64, paidAt time.Time, method string, payload []byte) error {
	if providerTradeNo == "" || amount <= 0 {
		return ErrInvalidPaymentCallback
	}
	if paidAt.IsZero() {
		paidAt = time.Now()
	}
	if method == "" {
		method = "ecpay"
	}

	return s.withTx(ctx, func(repos bookingRepos) error {
		// 每次交易從原始狀態開始，避免沿用回滾交易在記憶體中的變更。
		currentAttempt := *attempt
		if existingPayment, err := repos.payment.FindByPaymentNo(ctx, providerTradeNo); err == nil && existingPayment != nil {
			if currentAttempt.Status != domain.PaymentAttemptStatusSucceeded {
				if currentAttempt.MarkSucceeded(existingPayment.ID, providerTradeNo, payload, paidAt) {
					return repos.paymentAttempt.Save(ctx, &currentAttempt)
				}
			}
			return nil
		} else if err != nil && !errors.Is(err, repository.ErrPaymentNotFound) {
			return err
		}

		payment, err := s.finalizePayment(ctx, repos, PayOrderInput{
			OrderID:   attempt.OrderID,
			PaymentNo: providerTradeNo,
			Method:    method,
			Amount:    amount,
			PaidAt:    paidAt,
		})
		if err != nil {
			return err
		}

		if currentAttempt.MarkSucceeded(payment.ID, providerTradeNo, payload, paidAt) {
			return repos.paymentAttempt.Save(ctx, &currentAttempt)
		}
		return nil
	})
}

func (s *PaymentService) findPaymentAttemptForCallback(ctx context.Context, merchantTradeNo string) (*domain.PaymentAttempt, error) {
	attempt, err := s.PaymentAttemptRepo.FindByMerchantTradeNo(ctx, merchantTradeNo)
	if err == nil {
		return attempt, nil
	}
	if errors.Is(err, repository.ErrPaymentAttemptNotFound) {
		return nil, nil
	}
	return nil, err
}

func parseECPayPaymentTime(value string) (time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return time.Now(), nil
	}

	paidAt, err := time.ParseInLocation("2006/01/02 15:04:05", value, time.Local)
	if err != nil {
		return time.Time{}, ErrInvalidPaymentCallback
	}

	return paidAt, nil
}

func normalizeECPayPaymentMethod(value string) string {
	method := strings.TrimSpace(strings.ToLower(value))
	method = strings.ReplaceAll(method, " ", "_")
	if method == "" {
		return "ecpay"
	}
	return "ecpay_" + method
}
