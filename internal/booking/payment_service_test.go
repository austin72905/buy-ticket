package booking

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	bookingrepo "buy-ticket/api-booking/repository"
	"buy-ticket/internal/domain"
	"buy-ticket/internal/repository"

	"github.com/jackc/pgx/v5/pgconn"
)

type testPaymentDeps struct {
	SectionRepo        repository.SectionRepository
	ReservationRepo    repository.ReservationRepository
	OrderRepo          repository.OrderRepository
	PaymentRepo        repository.PaymentRepository
	PaymentAttemptRepo repository.PaymentAttemptRepository
	OutboxRepo         repository.OutboxEventRepository
	IdempotencyRepo    bookingrepo.IdempotencyRepository
}

func newTestPaymentService(deps testPaymentDeps) *PaymentService {
	if deps.SectionRepo == nil {
		deps.SectionRepo = &fakeSectionRepository{}
	}
	if deps.ReservationRepo == nil {
		deps.ReservationRepo = &fakeReservationRepository{}
	}
	if deps.OrderRepo == nil {
		deps.OrderRepo = &fakeOrderRepository{}
	}
	if deps.PaymentRepo == nil {
		deps.PaymentRepo = &fakePaymentRepository{}
	}
	if deps.PaymentAttemptRepo == nil {
		deps.PaymentAttemptRepo = &fakePaymentAttemptRepository{}
	}
	if deps.OutboxRepo == nil {
		deps.OutboxRepo = repository.NewMemoryOutboxEventRepository()
	}
	if deps.IdempotencyRepo == nil {
		deps.IdempotencyRepo = newFakeIdempotencyRepository()
	}

	return NewPaymentService(
		deps.SectionRepo,
		deps.ReservationRepo,
		deps.OrderRepo,
		deps.PaymentRepo,
		deps.PaymentAttemptRepo,
		deps.OutboxRepo,
		deps.IdempotencyRepo,
	)
}

func TestFinalizePaymentStopsBeforeConfirmingSaleOnReservationConflict(t *testing.T) {
	now := time.Now()
	section := &domain.Section{
		ID: 2, EventID: 1, ReservedQuantity: 2, TotalQuantity: 10, Status: domain.SectionStatusActive,
	}
	reservationRepo := &conflictingPaymentReservationRepository{
		fakeReservationRepository: &fakeReservationRepository{reservations: map[int64]*domain.Reservation{
			10: {ID: 10, EventID: 1, SectionID: 2, Quantity: 2, Status: domain.ReservationStatusHolding, ExpiresAt: now.Add(time.Minute)},
		}},
	}
	svc := newTestPaymentService(testPaymentDeps{
		SectionRepo:     &fakeSectionRepository{section: section},
		ReservationRepo: reservationRepo,
		OrderRepo: &fakeOrderRepository{orders: map[int64]*domain.Order{
			20: {ID: 20, ReservationID: 10, TotalAmount: 3600, Status: domain.OrderStatusPendingPayment, ExpiresAt: now.Add(time.Minute)},
		}},
	})

	_, err := svc.PayOrder(context.Background(), PayOrderInput{OrderID: 20, Amount: 3600, PaidAt: now})
	if !errors.Is(err, ErrReservationAlreadyUsed) {
		t.Fatalf("預訂狀態衝突時應停止付款，實際得到 %v", err)
	}
	if section.ReservedQuantity != 2 || section.SoldQuantity != 0 {
		t.Fatal("預訂更新失敗時應保留原本的庫存數量")
	}
}

type conflictingPaymentReservationRepository struct {
	*fakeReservationRepository
}

func (*conflictingPaymentReservationRepository) FindByIDForUpdate(context.Context, int64) (*domain.Reservation, error) {
	return nil, errors.New("付款流程應使用一般查詢讀取預訂")
}

func (*conflictingPaymentReservationRepository) UpdateStatus(_ context.Context, reservation *domain.Reservation, expectedStatus domain.ReservationStatus) error {
	if expectedStatus != domain.ReservationStatusHolding || reservation.Status != domain.ReservationStatusConfirmed {
		return errors.New("預期以保留中為條件將預訂更新為已確認")
	}
	return repository.ErrResourceStateConflict
}

func TestPaymentServicePayOrder(t *testing.T) {
	t.Run("訂單狀態已被其他交易更新時應停止付款", func(t *testing.T) {
		now := time.Now()
		orderRepo := &conflictingPaymentOrderRepository{
			fakeOrderRepository: &fakeOrderRepository{
				orders: map[int64]*domain.Order{
					20: {
						ID:            20,
						ReservationID: 10,
						TotalAmount:   3600,
						Status:        domain.OrderStatusPendingPayment,
						ExpiresAt:     now.Add(time.Minute),
					},
				},
			},
		}
		svc := newTestPaymentService(testPaymentDeps{OrderRepo: orderRepo})

		_, err := svc.PayOrder(context.Background(), PayOrderInput{OrderID: 20, Amount: 3600, PaidAt: now})
		if !errors.Is(err, ErrOrderCannotBePaid) {
			t.Fatalf("預期訂單狀態衝突時停止付款，實際得到 %v", err)
		}
		if orderRepo.expectedStatus != domain.OrderStatusPendingPayment {
			t.Fatalf("預期以待付款為更新條件，實際得到 %v", orderRepo.expectedStatus)
		}
	})

	t.Run("付款成功後應更新 payment、order、reservation、section", func(t *testing.T) {
		now := time.Now()
		orderRepo := &fakeOrderRepository{
			orders: map[int64]*domain.Order{
				20: {
					ID:            20,
					OrderNo:       "ORD-001",
					ReservationID: 10,
					UserID:        3,
					EventID:       1,
					SectionID:     2,
					Quantity:      2,
					UnitPrice:     1800,
					TotalAmount:   3600,
					Status:        domain.OrderStatusPendingPayment,
					ExpiresAt:     now.Add(10 * time.Minute),
				},
			},
			nextID: 20,
		}
		reservationRepo := &fakeReservationRepository{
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
					ExpiresAt:   now.Add(5 * time.Minute),
				},
			},
			nextID: 10,
		}
		sectionRepo := &fakeSectionRepository{
			section: &domain.Section{
				ID:               2,
				EventID:          1,
				ReservedQuantity: 2,
				SoldQuantity:     3,
				TotalQuantity:    10,
				Status:           domain.SectionStatusActive,
			},
		}
		paymentRepo := &fakePaymentRepository{}
		outboxRepo := repository.NewMemoryOutboxEventRepository()
		svc := newTestPaymentService(testPaymentDeps{
			SectionRepo:     sectionRepo,
			ReservationRepo: reservationRepo,
			OrderRepo:       orderRepo,
			PaymentRepo:     paymentRepo,
		})
		svc.OutboxRepo = outboxRepo

		payment, err := svc.PayOrder(context.Background(), PayOrderInput{
			OrderID:   20,
			PaymentNo: "PAY-001",
			Method:    "credit_card",
			Amount:    3600,
			PaidAt:    now,
		})

		if err != nil {
			t.Fatalf("預期付款成功，但得到錯誤: %v", err)
		}
		if payment.Status != domain.PaymentStatusPaid {
			t.Fatal("預期 payment 狀態為 paid")
		}
		if orderRepo.orders[20].Status != domain.OrderStatusPaid {
			t.Fatal("預期 order 狀態為 paid")
		}
		if reservationRepo.reservations[10].Status != domain.ReservationStatusConfirmed {
			t.Fatal("預期 reservation 狀態為 confirmed")
		}
		if sectionRepo.section.ReservedQuantity != 0 || sectionRepo.section.SoldQuantity != 5 {
			t.Fatalf("預期 reserved=0 sold=5，實際為 reserved=%d sold=%d", sectionRepo.section.ReservedQuantity, sectionRepo.section.SoldQuantity)
		}
		events, err := outboxRepo.ListPending(context.Background(), now, 10)
		if err != nil {
			t.Fatalf("expected outbox list pending success: %v", err)
		}
		if len(events) != 1 {
			t.Fatalf("expected 1 outbox event, got %d", len(events))
		}
		if events[0].EventType != OutboxEventPaymentSucceeded {
			t.Fatalf("expected payment succeeded outbox event, got %s", events[0].EventType)
		}
	})

	t.Run("付款成功必須設定 outbox repository", func(t *testing.T) {
		now := time.Now()
		orderRepo := &fakeOrderRepository{
			orders: map[int64]*domain.Order{
				20: {
					ID:            20,
					OrderNo:       "ORD-001",
					ReservationID: 10,
					UserID:        3,
					EventID:       1,
					SectionID:     2,
					Quantity:      2,
					UnitPrice:     1800,
					TotalAmount:   3600,
					Status:        domain.OrderStatusPendingPayment,
					ExpiresAt:     now.Add(10 * time.Minute),
				},
			},
			nextID: 20,
		}
		reservationRepo := &fakeReservationRepository{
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
					ExpiresAt:   now.Add(5 * time.Minute),
				},
			},
			nextID: 10,
		}
		sectionRepo := &fakeSectionRepository{
			section: &domain.Section{
				ID:               2,
				EventID:          1,
				ReservedQuantity: 2,
				SoldQuantity:     3,
				TotalQuantity:    10,
				Status:           domain.SectionStatusActive,
			},
		}
		defer func() {
			recovered := recover()
			if recovered == nil {
				t.Fatal("預期建立 service 時因 outbox repository 缺失而 panic")
			}
			if recovered != "outbox repository is required" {
				t.Fatalf("預期 panic 訊息為 outbox repository is required，實際為 %v", recovered)
			}
		}()

		_ = NewPaymentService(
			sectionRepo,
			reservationRepo,
			orderRepo,
			&fakePaymentRepository{},
			&fakePaymentAttemptRepository{},
			nil,
			newFakeIdempotencyRepository(),
		)
	})

	t.Run("付款金額不一致時應回傳錯誤", func(t *testing.T) {
		now := time.Now()
		orderRepo := &fakeOrderRepository{
			orders: map[int64]*domain.Order{
				20: {
					ID:            20,
					ReservationID: 10,
					TotalAmount:   3600,
					Status:        domain.OrderStatusPendingPayment,
					ExpiresAt:     now.Add(10 * time.Minute),
				},
			},
		}
		svc := newTestPaymentService(testPaymentDeps{
			SectionRepo:     &fakeSectionRepository{},
			ReservationRepo: &fakeReservationRepository{},
			OrderRepo:       orderRepo,
			PaymentRepo:     &fakePaymentRepository{},
		})

		_, err := svc.PayOrder(context.Background(), PayOrderInput{
			OrderID:   20,
			PaymentNo: "PAY-001",
			Method:    "credit_card",
			Amount:    3000,
			PaidAt:    now,
		})

		if !errors.Is(err, ErrPaymentAmountMismatch) {
			t.Fatalf("預期錯誤為 ErrPaymentAmountMismatch，實際為 %v", err)
		}
		if orderRepo.orders[20].Status != domain.OrderStatusPendingPayment {
			t.Fatal("金額不符時，訂單應維持待付款")
		}
	})
}

type conflictingPaymentOrderRepository struct {
	*fakeOrderRepository
	expectedStatus domain.OrderStatus
}

func TestIsRetryablePaymentTransactionError(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"序列化失敗", fmt.Errorf("付款交易失敗：%w", &pgconn.PgError{Code: "40001"}), true},
		{"死鎖", &pgconn.PgError{Code: "40P01"}, true},
		{"唯一約束衝突", &pgconn.PgError{Code: "23505"}, false},
		{"訂單狀態衝突", ErrOrderCannotBePaid, false},
		{"請求取消", context.Canceled, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isRetryablePaymentTransactionError(tc.err); got != tc.want {
				t.Fatalf("預期是否重試為 %t，實際為 %t", tc.want, got)
			}
		})
	}
}

func (r *conflictingPaymentOrderRepository) FindByIDForUpdate(context.Context, int64) (*domain.Order, error) {
	return nil, errors.New("付款流程應使用一般查詢讀取訂單")
}

func (r *conflictingPaymentOrderRepository) UpdateStatus(_ context.Context, _ int64, expectedStatus, _ domain.OrderStatus, _ *time.Time, _ time.Time) error {
	r.expectedStatus = expectedStatus
	return repository.ErrResourceStateConflict
}

func TestPaymentServiceHandleECPayCallback(t *testing.T) {
	t.Run("成功回呼會依訂單編號完成付款", func(t *testing.T) {
		orderRepo := &fakeOrderRepository{
			orders: map[int64]*domain.Order{
				20: {
					ID:            20,
					OrderNo:       "ORD-CB-001",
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
		}
		reservationRepo := &fakeReservationRepository{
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
		}
		sectionRepo := &fakeSectionRepository{
			section: &domain.Section{
				ID:               2,
				EventID:          1,
				ReservedQuantity: 2,
				SoldQuantity:     0,
				TotalQuantity:    10,
				Status:           domain.SectionStatusActive,
			},
		}
		paymentRepo := &fakePaymentRepository{}
		svc := newTestPaymentService(testPaymentDeps{
			SectionRepo:     sectionRepo,
			ReservationRepo: reservationRepo,
			OrderRepo:       orderRepo,
			PaymentRepo:     paymentRepo,
			PaymentAttemptRepo: repository.NewMemoryPaymentAttemptRepository([]*domain.PaymentAttempt{
				{
					ID:              30,
					OrderID:         20,
					Provider:        "mock_ecpay",
					MerchantTradeNo: "MT-CB-001",
					Method:          "credit_card",
					Amount:          3600,
					Status:          domain.PaymentAttemptStatusProcessing,
					CreatedAt:       time.Now(),
					UpdatedAt:       time.Now(),
				},
			}),
		})
		callback := VerifyMockPaymentCallbackInput{
			MerchantID:      "TEST_MERCHANT",
			MerchantTradeNo: "MT-CB-001",
			RtnCode:         "1",
			RtnMsg:          "交易成功",
			TradeNo:         "TRADE-001",
			TradeAmt:        "3600",
			PaymentDate:     "2026/06/11 18:30:00",
			PaymentType:     "Credit",
			TradeDate:       "2026/06/11 18:29:59",
			SimulatePaid:    "1",
			ReturnStatus:    "1",
		}
		svc.MockPaymentSignature = MockPaymentSignatureConfig{
			MerchantID: "TEST_MERCHANT",
			HashKey:    "TEST_SECRET",
			HashIV:     "TEST_HASH_IV",
		}
		callback.CheckMacValue = buildMockPaymentCheckMacValue(callback, svc.MockPaymentSignature)

		err := svc.HandleECPayCallback(context.Background(), HandleECPayCallbackInput{
			MerchantID:      callback.MerchantID,
			MerchantTradeNo: callback.MerchantTradeNo,
			RtnCode:         callback.RtnCode,
			RtnMsg:          callback.RtnMsg,
			TradeNo:         callback.TradeNo,
			TradeAmt:        callback.TradeAmt,
			PaymentDate:     callback.PaymentDate,
			PaymentType:     callback.PaymentType,
			TradeDate:       callback.TradeDate,
			SimulatePaid:    callback.SimulatePaid,
			CheckMacValue:   callback.CheckMacValue,
			ReturnStatus:    callback.ReturnStatus,
		})
		if err != nil {
			t.Fatalf("預期 callback 可成功入帳，實際錯誤: %v", err)
		}
		if orderRepo.orders[20].Status != domain.OrderStatusPaid {
			t.Fatal("預期 order 狀態變成 paid")
		}
		if reservationRepo.reservations[10].Status != domain.ReservationStatusConfirmed {
			t.Fatal("預期 reservation 狀態變成 confirmed")
		}
		payment, err := paymentRepo.FindByPaymentNo(context.Background(), "TRADE-001")
		if err != nil {
			t.Fatalf("預期建立 payment，實際錯誤: %v", err)
		}
		if payment.Method != "ecpay_credit" {
			t.Fatalf("預期 payment method=ecpay_credit，實際為 %s", payment.Method)
		}
	})

	t.Run("重複 callback 不會重複建立 payment", func(t *testing.T) {
		now := time.Now()
		orderRepo := &fakeOrderRepository{
			orders: map[int64]*domain.Order{
				22: {
					ID:            22,
					OrderNo:       "ORD-CB-003",
					ReservationID: 12,
					UserID:        3,
					EventID:       1,
					SectionID:     2,
					Quantity:      1,
					UnitPrice:     1800,
					TotalAmount:   1800,
					Status:        domain.OrderStatusPendingPayment,
					ExpiresAt:     now.Add(10 * time.Minute),
				},
			},
		}
		reservationRepo := &fakeReservationRepository{
			reservations: map[int64]*domain.Reservation{
				12: {
					ID:          12,
					EventID:     1,
					SectionID:   2,
					UserID:      3,
					Quantity:    1,
					UnitPrice:   1800,
					TotalAmount: 1800,
					Status:      domain.ReservationStatusHolding,
					ExpiresAt:   now.Add(5 * time.Minute),
				},
			},
		}
		sectionRepo := &fakeSectionRepository{
			section: &domain.Section{
				ID:               2,
				EventID:          1,
				ReservedQuantity: 1,
				TotalQuantity:    10,
				Status:           domain.SectionStatusActive,
			},
		}
		paymentRepo := &fakePaymentRepository{}
		attemptRepo := repository.NewMemoryPaymentAttemptRepository([]*domain.PaymentAttempt{
			{
				ID:              31,
				OrderID:         22,
				Provider:        "mock_ecpay",
				MerchantTradeNo: "MT-CB-003",
				Method:          "credit_card",
				Amount:          1800,
				Status:          domain.PaymentAttemptStatusProcessing,
				CreatedAt:       now,
				UpdatedAt:       now,
			},
		})
		svc := newTestPaymentService(testPaymentDeps{
			SectionRepo:        sectionRepo,
			ReservationRepo:    reservationRepo,
			OrderRepo:          orderRepo,
			PaymentRepo:        paymentRepo,
			PaymentAttemptRepo: attemptRepo,
		})
		callback := VerifyMockPaymentCallbackInput{
			MerchantID:      "TEST_MERCHANT",
			MerchantTradeNo: "MT-CB-003",
			RtnCode:         "1",
			RtnMsg:          "成功",
			TradeNo:         "TRADE-003",
			TradeAmt:        "1800",
			PaymentDate:     "2026/06/11 18:30:00",
			PaymentType:     "Credit",
			TradeDate:       "2026/06/11 18:29:59",
			SimulatePaid:    "1",
			ReturnStatus:    "1",
		}
		svc.MockPaymentSignature = MockPaymentSignatureConfig{
			MerchantID: "TEST_MERCHANT",
			HashKey:    "TEST_SECRET",
			HashIV:     "TEST_HASH_IV",
		}
		callback.CheckMacValue = buildMockPaymentCheckMacValue(callback, svc.MockPaymentSignature)
		input := HandleECPayCallbackInput{
			MerchantID:      callback.MerchantID,
			MerchantTradeNo: callback.MerchantTradeNo,
			RtnCode:         callback.RtnCode,
			RtnMsg:          callback.RtnMsg,
			TradeNo:         callback.TradeNo,
			TradeAmt:        callback.TradeAmt,
			PaymentDate:     callback.PaymentDate,
			PaymentType:     callback.PaymentType,
			TradeDate:       callback.TradeDate,
			SimulatePaid:    callback.SimulatePaid,
			CheckMacValue:   callback.CheckMacValue,
			ReturnStatus:    callback.ReturnStatus,
		}

		if err := svc.HandleECPayCallback(context.Background(), input); err != nil {
			t.Fatalf("第一次 callback 不應失敗：%v", err)
		}
		if err := svc.HandleECPayCallback(context.Background(), input); err != nil {
			t.Fatalf("重複 callback 不應失敗：%v", err)
		}
		if len(paymentRepo.payments) != 1 {
			t.Fatalf("重複 callback 不應重複建立 payment，實際為 %d", len(paymentRepo.payments))
		}
		attempt, err := attemptRepo.FindByMerchantTradeNo(context.Background(), "MT-CB-003")
		if err != nil {
			t.Fatalf("預期找到 payment attempt，實際錯誤：%v", err)
		}
		if attempt.Status != domain.PaymentAttemptStatusSucceeded {
			t.Fatalf("預期 attempt status succeeded，實際為 %v", attempt.Status)
		}
	})
	t.Run("失敗回呼不會建立付款", func(t *testing.T) {
		orderRepo := &fakeOrderRepository{
			orders: map[int64]*domain.Order{
				21: {
					ID:            21,
					OrderNo:       "ORD-CB-002",
					ReservationID: 11,
					Status:        domain.OrderStatusPendingPayment,
					TotalAmount:   3600,
					ExpiresAt:     time.Now().Add(10 * time.Minute),
				},
			},
		}
		paymentRepo := &fakePaymentRepository{}
		svc := newTestPaymentService(testPaymentDeps{
			SectionRepo:     &fakeSectionRepository{},
			ReservationRepo: &fakeReservationRepository{},
			OrderRepo:       orderRepo,
			PaymentRepo:     paymentRepo,
		})
		callback := VerifyMockPaymentCallbackInput{
			MerchantID:      "TEST_MERCHANT",
			MerchantTradeNo: "ORD-CB-002",
			RtnCode:         "0",
			RtnMsg:          "交易失敗",
			TradeNo:         "TRADE-FAIL-001",
			TradeAmt:        "3600",
			PaymentDate:     "2026/06/11 18:30:00",
			PaymentType:     "Credit",
			TradeDate:       "2026/06/11 18:29:59",
			SimulatePaid:    "1",
			ReturnStatus:    "0",
		}
		svc.MockPaymentSignature = MockPaymentSignatureConfig{
			MerchantID: "TEST_MERCHANT",
			HashKey:    "TEST_SECRET",
			HashIV:     "TEST_HASH_IV",
		}
		callback.CheckMacValue = buildMockPaymentCheckMacValue(callback, svc.MockPaymentSignature)

		err := svc.HandleECPayCallback(context.Background(), HandleECPayCallbackInput{
			MerchantID:      callback.MerchantID,
			MerchantTradeNo: callback.MerchantTradeNo,
			RtnCode:         callback.RtnCode,
			RtnMsg:          callback.RtnMsg,
			TradeNo:         callback.TradeNo,
			TradeAmt:        callback.TradeAmt,
			PaymentDate:     callback.PaymentDate,
			PaymentType:     callback.PaymentType,
			TradeDate:       callback.TradeDate,
			SimulatePaid:    callback.SimulatePaid,
			CheckMacValue:   callback.CheckMacValue,
			ReturnStatus:    callback.ReturnStatus,
		})
		if err != nil {
			t.Fatalf("預期失敗回呼直接略過，實際錯誤: %v", err)
		}
		if len(paymentRepo.payments) != 0 {
			t.Fatal("預期失敗回呼不建立 payment")
		}
		if orderRepo.orders[21].Status != domain.OrderStatusPendingPayment {
			t.Fatal("預期 order 維持 pending_payment")
		}
	})
}

func TestPaymentServiceReconcilePaymentAttempts(t *testing.T) {
	now := time.Now()
	orderRepo := &fakeOrderRepository{
		orders: map[int64]*domain.Order{
			20: {
				ID:            20,
				OrderNo:       "ORD-RC-001",
				ReservationID: 10,
				UserID:        3,
				EventID:       1,
				SectionID:     2,
				Quantity:      2,
				UnitPrice:     1800,
				TotalAmount:   3600,
				Status:        domain.OrderStatusPendingPayment,
				ExpiresAt:     now.Add(10 * time.Minute),
			},
		},
	}
	reservationRepo := &fakeReservationRepository{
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
				ExpiresAt:   now.Add(5 * time.Minute),
			},
		},
	}
	sectionRepo := &fakeSectionRepository{
		section: &domain.Section{
			ID:               2,
			EventID:          1,
			ReservedQuantity: 2,
			SoldQuantity:     0,
			TotalQuantity:    10,
			Status:           domain.SectionStatusActive,
		},
	}
	attemptRepo := repository.NewMemoryPaymentAttemptRepository([]*domain.PaymentAttempt{
		{
			ID:              30,
			OrderID:         20,
			Provider:        "mock_ecpay_primary",
			MerchantTradeNo: "MT-RC-001",
			Method:          "credit_card",
			Amount:          3600,
			Status:          domain.PaymentAttemptStatusProcessing,
			CreatedAt:       now.Add(-3 * time.Minute),
			UpdatedAt:       now.Add(-3 * time.Minute),
		},
	})
	svc := newTestPaymentService(testPaymentDeps{
		SectionRepo:        sectionRepo,
		ReservationRepo:    reservationRepo,
		OrderRepo:          orderRepo,
		PaymentRepo:        &fakePaymentRepository{},
		PaymentAttemptRepo: attemptRepo,
	})
	svc.MockPaymentClient = &fakeMockPaymentQueryClient{
		result: &MockPaymentQueryResult{
			MerchantTradeNo: "MT-RC-001",
			ProviderTradeNo: "TRADE-RC-001",
			Amount:          3600,
			PaidAt:          now,
			Method:          "Credit",
			Status:          MockPaymentQueryStatusSuccess,
		},
		payload: []byte(`{"status":"SUCCESS"}`),
	}

	count, err := svc.ReconcilePaymentAttempts(context.Background(), ReconcilePaymentAttemptsInput{
		Now:         now,
		Delay:       2 * time.Minute,
		RetryAfter:  30 * time.Second,
		Limit:       100,
		MaxAttempts: 5,
	})
	if err != nil {
		t.Fatalf("reconcile payment attempts should not fail: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 reconciled attempt, got %d", count)
	}
	if orderRepo.orders[20].Status != domain.OrderStatusPaid {
		t.Fatalf("expected order paid, got %d", orderRepo.orders[20].Status)
	}
	if reservationRepo.reservations[10].Status != domain.ReservationStatusConfirmed {
		t.Fatalf("expected reservation confirmed, got %d", reservationRepo.reservations[10].Status)
	}
	attempt, err := attemptRepo.FindByMerchantTradeNo(context.Background(), "MT-RC-001")
	if err != nil {
		t.Fatalf("expected attempt exists: %v", err)
	}
	if attempt.Status != domain.PaymentAttemptStatusSucceeded {
		t.Fatalf("expected attempt succeeded, got %d", attempt.Status)
	}
}

func TestPaymentServiceVerifyMockPaymentCallback(t *testing.T) {
	t.Run("簽章正確可通過驗證", func(t *testing.T) {
		svc := newTestPaymentService(testPaymentDeps{
			SectionRepo:     &fakeSectionRepository{},
			ReservationRepo: &fakeReservationRepository{},
			OrderRepo:       &fakeOrderRepository{},
			PaymentRepo:     &fakePaymentRepository{},
		})
		svc.MockPaymentSignature = MockPaymentSignatureConfig{
			MerchantID: "TEST_MERCHANT",
			HashKey:    "TEST_SECRET",
			HashIV:     "TEST_HASH_IV",
		}
		input := VerifyMockPaymentCallbackInput{
			MerchantID:      "TEST_MERCHANT",
			MerchantTradeNo: "ORD-SIGN-001",
			RtnCode:         "1",
			RtnMsg:          "交易成功",
			TradeNo:         "TRADE-SIGN-001",
			TradeAmt:        "1200",
			PaymentDate:     "2026/06/11 18:30:00",
			PaymentType:     "Credit",
			TradeDate:       "2026/06/11 18:29:59",
			SimulatePaid:    "1",
			ReturnStatus:    "1",
		}
		input.CheckMacValue = buildMockPaymentCheckMacValue(input, svc.MockPaymentSignature)

		if err := svc.VerifyMockPaymentCallback(input); err != nil {
			t.Fatalf("預期驗簽成功，實際錯誤: %v", err)
		}
	})

	t.Run("簽章錯誤會被拒絕", func(t *testing.T) {
		svc := newTestPaymentService(testPaymentDeps{
			SectionRepo:     &fakeSectionRepository{},
			ReservationRepo: &fakeReservationRepository{},
			OrderRepo:       &fakeOrderRepository{},
			PaymentRepo:     &fakePaymentRepository{},
		})
		svc.MockPaymentSignature = MockPaymentSignatureConfig{
			MerchantID: "TEST_MERCHANT",
			HashKey:    "TEST_SECRET",
			HashIV:     "TEST_HASH_IV",
		}

		err := svc.VerifyMockPaymentCallback(VerifyMockPaymentCallbackInput{
			MerchantID:      "TEST_MERCHANT",
			MerchantTradeNo: "ORD-SIGN-002",
			RtnCode:         "1",
			RtnMsg:          "交易成功",
			TradeNo:         "TRADE-SIGN-002",
			TradeAmt:        "1200",
			PaymentDate:     "2026/06/11 18:30:00",
			PaymentType:     "Credit",
			TradeDate:       "2026/06/11 18:29:59",
			SimulatePaid:    "1",
			ReturnStatus:    "1",
			CheckMacValue:   "BAD_SIGNATURE",
		})
		if !errors.Is(err, ErrInvalidPaymentSignature) {
			t.Fatalf("預期錯誤為 ErrInvalidPaymentSignature，實際為 %v", err)
		}
	})
}
