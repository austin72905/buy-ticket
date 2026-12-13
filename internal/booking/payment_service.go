package booking

import (
	"context"
	"errors"
	"fmt"
	"time"

	bookingrepo "buy-ticket/api-booking/repository"
	"buy-ticket/internal/apperror"
	"buy-ticket/internal/domain"
	"buy-ticket/internal/repository"

	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrOrderCannotBePaid             = apperror.New("ORDER_CANNOT_BE_PAID", "order cannot be paid")
	ErrPaymentAmountMismatch         = apperror.New("PAYMENT_AMOUNT_MISMATCH", "payment amount mismatch")
	ErrOutboxRepositoryNotConfigured = errors.New("outbox repository is not configured")
)

// PaymentService 負責付款、金流回呼、冪等檢查與付款對帳。
type PaymentService struct {
	DB                     *pgxpool.Pool
	SectionRepo            repository.SectionRepository
	ReservationRepo        repository.ReservationRepository
	OrderRepo              repository.OrderRepository
	PaymentRepo            repository.PaymentRepository
	PaymentAttemptRepo     repository.PaymentAttemptRepository
	OutboxRepo             repository.OutboxEventRepository
	IdempotencyRepo        bookingrepo.IdempotencyRepository
	MockPaymentClient      MockPaymentClient
	MockPaymentRouter      *MockPaymentProviderRouter
	MockPaymentCallbackURL string
	MockPaymentSignature   MockPaymentSignatureConfig
}

// NewPaymentService 建立付款服務，供前台 API 與背景排程使用。
func NewPaymentService(
	sectionRepo repository.SectionRepository,
	reservationRepo repository.ReservationRepository,
	orderRepo repository.OrderRepository,
	paymentRepo repository.PaymentRepository,
	paymentAttemptRepo repository.PaymentAttemptRepository,
	outboxRepo repository.OutboxEventRepository,
	idempotencyRepo bookingrepo.IdempotencyRepository,
) *PaymentService {
	if sectionRepo == nil || reservationRepo == nil || orderRepo == nil {
		panic("section, reservation and order repositories are required")
	}
	if paymentRepo == nil {
		panic("payment repository is required")
	}
	if paymentAttemptRepo == nil {
		panic("payment attempt repository is required")
	}
	if outboxRepo == nil {
		panic("outbox repository is required")
	}
	if idempotencyRepo == nil {
		panic("idempotency repository is required")
	}

	return &PaymentService{
		SectionRepo:        sectionRepo,
		ReservationRepo:    reservationRepo,
		OrderRepo:          orderRepo,
		PaymentRepo:        paymentRepo,
		PaymentAttemptRepo: paymentAttemptRepo,
		OutboxRepo:         outboxRepo,
		IdempotencyRepo:    idempotencyRepo,
	}
}

// PayOrderInput 保存完成付款所需的訂單及金流資訊。
type PayOrderInput struct {
	OrderID   int64
	PaymentNo string
	Method    string
	Amount    int64
	PaidAt    time.Time
}

// GetOrder 取得付款前用來驗證會員身分的訂單。
func (s *PaymentService) GetOrder(ctx context.Context, orderID int64) (*domain.Order, error) {
	return s.OrderRepo.FindByID(ctx, orderID)
}

// PayOrder 把一筆待付款訂單標記為已付款 (最後更新的那個動作)
func (s *PaymentService) PayOrder(ctx context.Context, input PayOrderInput) (*domain.Payment, error) {
	var payment *domain.Payment

	err := s.withTx(ctx, func(repos bookingRepos) error {
		createdPayment, err := s.finalizePayment(ctx, repos, input)
		if err != nil {
			return err
		}

		payment = createdPayment
		return nil
	})
	if err != nil {
		return nil, err
	}

	return payment, nil
}

// 付款成功後，更新系統內部的訂單、庫存與付款紀錄
func (s *PaymentService) finalizePayment(ctx context.Context, repos bookingRepos, input PayOrderInput) (*domain.Payment, error) {
	if repos.outbox == nil {
		return nil, ErrOutboxRepositoryNotConfigured
	}

	// 查詢訂單，稍後以待付款狀態為條件更新。
	currentOrder, err := repos.order.FindByID(ctx, input.OrderID)
	if err != nil {
		return nil, err
	}
	order := *currentOrder

	paidAt := input.PaidAt
	if paidAt.IsZero() {
		paidAt = time.Now()
	}

	paymentNo := input.PaymentNo
	if paymentNo == "" {
		paymentNo = generatePaymentNo(paidAt)
	}

	amount := input.Amount
	if amount == 0 {
		amount = order.TotalAmount
	}

	// 標記為已付款
	if !order.MarkPaid(paidAt) {
		return nil, ErrOrderCannotBePaid
	}

	if amount != order.TotalAmount {
		return nil, ErrPaymentAmountMismatch
	}

	// 更新該筆訂單，且該筆訂單原本要是待付款
	// 為了避免 排程已經把逾期的訂單改為已逾期，所以要傳入 expected status
	if err := updateOrderStatus(
		ctx,
		repos.order,
		order.ID,
		domain.OrderStatusPendingPayment,
		order.Status,
		&paidAt,
		order.UpdatedAt); err != nil {
		if errors.Is(err, repository.ErrResourceStateConflict) {
			return nil, ErrOrderCannotBePaid
		}
		return nil, err
	}

	// 查詢預訂紀錄，稍後以保留中狀態為條件更新。
	currentReservation, err := repos.reservation.FindByID(ctx, order.ReservationID)
	if err != nil {
		return nil, err
	}
	reservation := *currentReservation

	if !reservation.Confirm(paidAt) {
		return nil, ErrReservationAlreadyUsed
	}

	section, err := repos.section.FindByEventAndID(ctx, reservation.EventID, reservation.SectionID)
	if err != nil {
		return nil, err
	}

	payment := &domain.Payment{
		OrderID:   order.ID,
		PaymentNo: paymentNo,
		Method:    input.Method,
		Amount:    amount,
		Status:    domain.PaymentStatusPending,
		CreatedAt: paidAt,
		UpdatedAt: paidAt,
	}

	if !payment.MarkPaid(paidAt) {
		return nil, ErrOrderCannotBePaid
	}

	if err := updateReservationStatus(ctx, repos.reservation, &reservation, domain.ReservationStatusHolding); err != nil {
		if errors.Is(err, repository.ErrResourceStateConflict) {
			return nil, ErrReservationAlreadyUsed
		}
		return nil, err
	}

	if _, err := repos.section.ConfirmSale(ctx, section.EventID, section.ID, reservation.Quantity, paidAt); err != nil {
		if errors.Is(err, repository.ErrSectionNotFound) {
			return nil, ErrSectionNotReservable
		}
		return nil, err
	}

	if err := repos.payment.CreateFromOrder(ctx, payment, &order); err != nil {
		return nil, err
	}

	event, err := newPaymentSucceededOutboxEvent(&order, &reservation, payment, paidAt)
	if err != nil {
		return nil, err
	}
	if err := repos.outbox.Create(ctx, event); err != nil {
		return nil, err
	}

	return payment, nil
}

func generatePaymentNo(paidAt time.Time) string {
	return fmt.Sprintf("PAY-%s", paidAt.UTC().Format("20060102150405-000000000"))
}

// GetPaymentByPaymentNo 依付款編號查詢交易。
func (s *PaymentService) GetPaymentByPaymentNo(ctx context.Context, paymentNo string) (*domain.Payment, error) {
	return s.PaymentRepo.FindByPaymentNo(ctx, paymentNo)
}

// ListPaymentsByUserID 查詢會員的付款紀錄。
func (s *PaymentService) ListPaymentsByUserID(ctx context.Context, userID int64) ([]domain.Payment, error) {
	return s.PaymentRepo.ListByUserID(ctx, userID)
}
