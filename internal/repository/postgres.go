package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	admindomain "buy-ticket/api-bgmanage/domain"
	db "buy-ticket/db/sqlc"
	"buy-ticket/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type PostgresEventRepository struct {
	queries *db.Queries
}

type PostgresSectionRepository struct {
	queries *db.Queries
}

type PostgresReservationRepository struct {
	queries *db.Queries
}

type PostgresOrderRepository struct {
	queries *db.Queries
}

type PostgresPaymentRepository struct {
	queries *db.Queries
}

type PostgresPaymentAttemptRepository struct {
	queries *db.Queries
}

type PostgresOutboxEventRepository struct {
	queries *db.Queries
}

func NewPostgresEventRepository(queries *db.Queries) *PostgresEventRepository {
	return &PostgresEventRepository{queries: queries}
}

func NewPostgresSectionRepository(queries *db.Queries) *PostgresSectionRepository {
	return &PostgresSectionRepository{queries: queries}
}

func NewPostgresReservationRepository(queries *db.Queries) *PostgresReservationRepository {
	return &PostgresReservationRepository{queries: queries}
}

func NewPostgresOrderRepository(queries *db.Queries) *PostgresOrderRepository {
	return &PostgresOrderRepository{queries: queries}
}

func NewPostgresPaymentRepository(queries *db.Queries) *PostgresPaymentRepository {
	return &PostgresPaymentRepository{queries: queries}
}

func NewPostgresPaymentAttemptRepository(queries *db.Queries) *PostgresPaymentAttemptRepository {
	return &PostgresPaymentAttemptRepository{queries: queries}
}

func NewPostgresOutboxEventRepository(queries *db.Queries) *PostgresOutboxEventRepository {
	return &PostgresOutboxEventRepository{queries: queries}
}

func (r *PostgresEventRepository) FindByID(ctx context.Context, eventID int64) (*domain.Event, error) {
	record, err := r.queries.GetEventByID(ctx, eventID)
	if err != nil {
		return nil, err
	}

	return toDomainEventFromGetEventByID(record), nil
}

func (r *PostgresEventRepository) List(ctx context.Context) ([]domain.Event, error) {
	records, err := r.queries.ListEvents(ctx)
	if err != nil {
		return nil, err
	}

	events := make([]domain.Event, 0, len(records))
	for _, record := range records {
		events = append(events, *toDomainEventFromListEvents(record))
	}

	return events, nil
}

func (r *PostgresEventRepository) ListAdminEvents(ctx context.Context, organizerID *int64) ([]domain.Event, error) {
	organizerIDValue := int64(0)
	if organizerID != nil {
		organizerIDValue = *organizerID
	}

	records, err := r.queries.ListAdminEvents(ctx, organizerIDValue)
	if err != nil {
		return nil, err
	}

	events := make([]domain.Event, 0, len(records))
	for _, record := range records {
		events = append(events, *toDomainEventFromListAdminEvents(record))
	}

	return events, nil
}

func (r *PostgresEventRepository) FindAdminEventByID(ctx context.Context, eventID int64, organizerID *int64) (*domain.Event, error) {
	organizerIDValue := int64(0)
	if organizerID != nil {
		organizerIDValue = *organizerID
	}

	record, err := r.queries.GetAdminEventByID(ctx, db.GetAdminEventByIDParams{
		EventID:     eventID,
		OrganizerID: organizerIDValue,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEventNotFound
		}
		return nil, err
	}

	return toDomainEventFromGetAdminEventByID(record), nil
}

func (r *PostgresEventRepository) CreateAdminEvent(ctx context.Context, event *domain.Event) error {
	record, err := r.queries.CreateEvent(ctx, db.CreateEventParams{
		OrganizerID: event.OrganizerID,
		Name:        event.Name,
		Venue:       event.Venue,
		Status:      int16(event.Status),
		StartAt:     Timestamp(event.StartAt),
		EndAt:       Timestamp(event.EndAt),
		SaleStartAt: Timestamp(event.SaleStartAt),
		SaleEndAt:   Timestamp(event.SaleEndAt),
	})
	if err != nil {
		return err
	}

	*event = *toDomainEventFromCreateEvent(record)
	return nil
}

func (r *PostgresEventRepository) UpdateAdminEvent(ctx context.Context, event *domain.Event) error {
	record, err := r.queries.UpdateEvent(ctx, db.UpdateEventParams{
		ID:          event.ID,
		OrganizerID: event.OrganizerID,
		Name:        event.Name,
		Venue:       event.Venue,
		Status:      int16(event.Status),
		StartAt:     Timestamp(event.StartAt),
		EndAt:       Timestamp(event.EndAt),
		SaleStartAt: Timestamp(event.SaleStartAt),
		SaleEndAt:   Timestamp(event.SaleEndAt),
		UpdatedAt:   Timestamp(event.UpdatedAt),
		Version:     event.Version,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceVersionConflict
		}
		return err
	}

	*event = *toDomainEventFromUpdateEvent(record)
	return nil
}

func (r *PostgresEventRepository) AdvanceEventStatuses(ctx context.Context, now time.Time) (int64, error) {
	return r.queries.AdvanceEventStatuses(ctx, Timestamp(now))
}

func (r *PostgresEventRepository) ListAdminEventSections(ctx context.Context, eventID int64, organizerID *int64) ([]domain.Section, error) {
	organizerIDValue := int64(0)
	if organizerID != nil {
		organizerIDValue = *organizerID
	}

	records, err := r.queries.ListAdminEventSections(ctx, db.ListAdminEventSectionsParams{
		EventID:     eventID,
		OrganizerID: organizerIDValue,
	})
	if err != nil {
		return nil, err
	}

	sections := make([]domain.Section, 0, len(records))
	for _, record := range records {
		sections = append(sections, *toDomainSectionFromListAdminEventSections(record))
	}

	return sections, nil
}

func (r *PostgresEventRepository) CreateAdminEventSection(ctx context.Context, eventID int64, organizerID *int64, section *domain.Section) error {
	event, err := r.FindAdminEventByID(ctx, eventID, organizerID)
	if err != nil {
		return err
	}

	record, err := r.queries.CreateSection(ctx, db.CreateSectionParams{
		EventID:          eventID,
		EventName:        event.Name,
		SectionName:      section.Name,
		Price:            section.Price,
		TotalQuantity:    int32(section.TotalQuantity),
		ReservedQuantity: int32(section.ReservedQuantity),
		SoldQuantity:     int32(section.SoldQuantity),
		PurchaseLimit:    int32(section.PurchaseLimit),
		Status:           int16(section.Status),
	})
	if err != nil {
		return err
	}

	*section = *toDomainSectionFromCreateSection(record)
	return nil
}

func (r *PostgresEventRepository) UpdateAdminEventSection(ctx context.Context, eventID int64, organizerID *int64, section *domain.Section) error {
	if _, err := r.FindAdminEventByID(ctx, eventID, organizerID); err != nil {
		return err
	}

	record, err := r.queries.UpdateSection(ctx, db.UpdateSectionParams{
		EventID:       eventID,
		ID:            section.ID,
		SectionName:   section.Name,
		Price:         section.Price,
		TotalQuantity: int32(section.TotalQuantity),
		PurchaseLimit: int32(section.PurchaseLimit),
		Status:        int16(section.Status),
		UpdatedAt:     Timestamp(section.UpdatedAt),
		Version:       section.Version,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrResourceVersionConflict
		}
		return err
	}

	*section = *toDomainSectionFromUpdateSection(record)
	return nil
}

func (r *PostgresSectionRepository) FindByEventAndID(ctx context.Context, eventID, sectionID int64) (*domain.Section, error) {
	record, err := r.queries.GetSectionByEventAndID(ctx, db.GetSectionByEventAndIDParams{
		EventID: eventID,
		ID:      sectionID,
	})
	if err != nil {
		return nil, err
	}

	return toDomainSectionFromGetSectionByEventAndID(record), nil
}

func (r *PostgresSectionRepository) ListAll(ctx context.Context) ([]domain.Section, error) {
	records, err := r.queries.ListAllSections(ctx)
	if err != nil {
		return nil, err
	}

	sections := make([]domain.Section, 0, len(records))
	for _, record := range records {
		sections = append(sections, *toDomainSectionFromListAllSections(record))
	}

	return sections, nil
}

func (r *PostgresSectionRepository) ListByEventID(ctx context.Context, eventID int64) ([]domain.Section, error) {
	records, err := r.queries.ListSectionsByEventID(ctx, eventID)
	if err != nil {
		return nil, err
	}

	sections := make([]domain.Section, 0, len(records))
	for _, record := range records {
		sections = append(sections, *toDomainSectionFromListSectionsByEventID(record))
	}

	return sections, nil
}

func (r *PostgresSectionRepository) ReserveInventory(ctx context.Context, eventID, sectionID int64, quantity int, now time.Time) (*domain.Section, error) {
	record, err := r.queries.ReserveSectionInventory(ctx, db.ReserveSectionInventoryParams{
		EventID:   eventID,
		ID:        sectionID,
		Quantity:  int32(quantity),
		UpdatedAt: Timestamp(now),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSectionNotFound
		}
		return nil, err
	}

	return toDomainSectionFromReserveSectionInventory(record), nil
}

func (r *PostgresSectionRepository) ReleaseInventory(ctx context.Context, eventID, sectionID int64, quantity int, now time.Time) (*domain.Section, error) {
	record, err := r.queries.ReleaseSectionInventory(ctx, db.ReleaseSectionInventoryParams{
		EventID:   eventID,
		ID:        sectionID,
		Quantity:  int32(quantity),
		UpdatedAt: Timestamp(now),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSectionNotFound
		}
		return nil, err
	}

	return toDomainSectionFromReleaseSectionInventory(record), nil
}

func (r *PostgresSectionRepository) ConfirmSale(ctx context.Context, eventID, sectionID int64, quantity int, now time.Time) (*domain.Section, error) {
	record, err := r.queries.ConfirmSectionSale(ctx, db.ConfirmSectionSaleParams{
		EventID:   eventID,
		ID:        sectionID,
		Quantity:  int32(quantity),
		UpdatedAt: Timestamp(now),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrSectionNotFound
		}
		return nil, err
	}

	return toDomainSectionFromConfirmSectionSale(record), nil
}

func (r *PostgresSectionRepository) Save(ctx context.Context, section *domain.Section) error {
	if section.ID == 0 {
		event, err := r.queries.GetEventByID(ctx, section.EventID)
		if err != nil {
			return err
		}

		record, err := r.queries.CreateSection(ctx, db.CreateSectionParams{
			EventID:          section.EventID,
			EventName:        event.Name,
			SectionName:      section.Name,
			Price:            section.Price,
			TotalQuantity:    int32(section.TotalQuantity),
			ReservedQuantity: int32(section.ReservedQuantity),
			SoldQuantity:     int32(section.SoldQuantity),
			PurchaseLimit:    int32(section.PurchaseLimit),
			Status:           int16(section.Status),
		})
		if err != nil {
			return err
		}

		*section = *toDomainSectionFromCreateSection(record)
		return nil
	}

	return r.queries.UpdateSectionInventory(ctx, db.UpdateSectionInventoryParams{
		ID:               section.ID,
		ReservedQuantity: int32(section.ReservedQuantity),
		SoldQuantity:     int32(section.SoldQuantity),
		Status:           int16(section.Status),
		UpdatedAt:        Timestamp(section.UpdatedAt),
	})
}

func (r *PostgresReservationRepository) FindByID(ctx context.Context, reservationID int64) (*domain.Reservation, error) {
	record, err := r.queries.GetReservationByID(ctx, reservationID)
	if err != nil {
		return nil, err
	}

	return toDomainReservation(record), nil
}

func (r *PostgresReservationRepository) FindByIDForUpdate(ctx context.Context, reservationID int64) (*domain.Reservation, error) {
	record, err := r.queries.GetReservationByIDForUpdate(ctx, reservationID)
	if err != nil {
		return nil, err
	}

	return toDomainReservation(record), nil
}

func (r *PostgresReservationRepository) ListByUserID(ctx context.Context, userID int64) ([]domain.Reservation, error) {
	records, err := r.queries.ListReservationsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	reservations := make([]domain.Reservation, 0, len(records))
	for _, record := range records {
		reservations = append(reservations, *toDomainReservation(record))
	}

	return reservations, nil
}

func (r *PostgresReservationRepository) FindActiveByUserAndEvent(ctx context.Context, userID, eventID int64, now time.Time) (*domain.Reservation, error) {
	record, err := r.queries.GetActiveReservationByUserAndEvent(ctx, db.GetActiveReservationByUserAndEventParams{
		UserID:    userID,
		EventID:   eventID,
		ExpiresAt: Timestamp(now),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrReservationNotFound
		}
		return nil, err
	}

	return toDomainReservation(record), nil
}

func (r *PostgresReservationRepository) Save(ctx context.Context, reservation *domain.Reservation) error {
	if reservation.ID == 0 {
		event, err := r.queries.GetEventByID(ctx, reservation.EventID)
		if err != nil {
			return err
		}

		section, err := r.queries.GetSectionByEventAndID(ctx, db.GetSectionByEventAndIDParams{
			EventID: reservation.EventID,
			ID:      reservation.SectionID,
		})
		if err != nil {
			return err
		}

		return r.CreateFromEventSection(ctx, reservation, toDomainEventFromGetEventByID(event), toDomainSectionFromGetSectionByEventAndID(section))
	}

	return r.queries.UpdateReservationStatus(ctx, db.UpdateReservationStatusParams{
		ID:        reservation.ID,
		Status:    int16(reservation.Status),
		UpdatedAt: Timestamp(reservation.UpdatedAt),
	})
}

func (r *PostgresReservationRepository) UpdateStatus(ctx context.Context, reservation *domain.Reservation, expectedStatus domain.ReservationStatus) error {
	rowsAffected, err := r.queries.UpdateReservationStatusIfCurrent(ctx, db.UpdateReservationStatusIfCurrentParams{
		ID:             reservation.ID,
		Status:         int16(reservation.Status),
		UpdatedAt:      Timestamp(reservation.UpdatedAt),
		ExpectedStatus: int16(expectedStatus),
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrResourceStateConflict
	}
	return nil
}

func (r *PostgresReservationRepository) CreateFromEventSection(ctx context.Context, reservation *domain.Reservation, event *domain.Event, section *domain.Section) error {
	if reservation.EventID != event.ID || reservation.EventID != section.EventID || reservation.SectionID != section.ID {
		return ErrReservationSnapshotMismatch
	}

	record, err := r.queries.CreateReservation(ctx, db.CreateReservationParams{
		ReservationNo: buildReservationNo(reservation.UserID),
		EventID:       reservation.EventID,
		EventName:     event.Name,
		SectionID:     reservation.SectionID,
		SectionName:   section.Name,
		UserID:        reservation.UserID,
		UserName:      "",
		Quantity:      int32(reservation.Quantity),
		UnitPrice:     reservation.UnitPrice,
		TotalAmount:   reservation.TotalAmount,
		Status:        int16(reservation.Status),
		ExpiresAt:     Timestamp(reservation.ExpiresAt),
		CreatedAt:     Timestamp(reservation.CreatedAt),
		UpdatedAt:     Timestamp(reservation.UpdatedAt),
	})
	if err != nil {
		return err
	}

	*reservation = *toDomainReservation(record)
	return nil
}

// ListExpiredHolding 依逾時順序列出尚未建單的保留紀錄。
func (r *PostgresReservationRepository) ListExpiredHolding(ctx context.Context, now time.Time, limit int) ([]domain.Reservation, error) {
	rows, err := r.queries.ListExpiredHoldingReservations(ctx, db.ListExpiredHoldingReservationsParams{
		ExpiresAt: Timestamp(now),
		Limit:     int32(limit),
	})
	if err != nil {
		return nil, err
	}
	reservations := make([]domain.Reservation, 0, len(rows))
	for _, row := range rows {
		reservations = append(reservations, *toDomainReservation(row))
	}
	return reservations, nil
}

// HasOrderForReservation 檢查保留紀錄是否已建立訂單。
func (r *PostgresOrderRepository) HasOrderForReservation(ctx context.Context, reservationID int64) (bool, error) {
	return r.queries.HasOrderForReservation(ctx, reservationID)
}

func (r *PostgresOrderRepository) FindByID(ctx context.Context, orderID int64) (*domain.Order, error) {
	record, err := r.queries.GetOrderByID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	return toDomainOrder(record), nil
}

func (r *PostgresOrderRepository) FindByIDForUpdate(ctx context.Context, orderID int64) (*domain.Order, error) {
	record, err := r.queries.GetOrderByIDForUpdate(ctx, orderID)
	if err != nil {
		return nil, err
	}

	return toDomainOrder(record), nil
}

func (r *PostgresOrderRepository) FindByOrderNo(ctx context.Context, orderNo string) (*domain.Order, error) {
	record, err := r.queries.GetOrderByOrderNo(ctx, orderNo)
	if err != nil {
		return nil, err
	}

	return toDomainOrder(record), nil
}

func (r *PostgresOrderRepository) ListByUserID(ctx context.Context, userID int64) ([]domain.Order, error) {
	records, err := r.queries.ListOrdersByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	orders := make([]domain.Order, 0, len(records))
	for _, record := range records {
		orders = append(orders, *toDomainOrder(record))
	}

	return orders, nil
}

func (r *PostgresOrderRepository) ListAdminOrders(ctx context.Context, filter admindomain.AdminOrderListFilter) ([]admindomain.AdminOrder, error) {
	organizerID := int64(0)
	if filter.OrganizerID != nil {
		organizerID = *filter.OrganizerID
	}

	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}

	records, err := r.queries.ListAdminOrders(ctx, db.ListAdminOrdersParams{
		OrganizerID:     organizerID,
		EventID:         filter.EventID,
		UserID:          filter.UserID,
		Status:          int16(filter.Status),
		CursorCreatedAt: NullableTimestamp(filter.Cursor.CreatedAt),
		CursorID:        filter.Cursor.ID,
		PageLimit:       int32(limit),
	})
	if err != nil {
		return nil, err
	}

	orders := make([]admindomain.AdminOrder, 0, len(records))
	for _, record := range records {
		orders = append(orders, *toDomainAdminOrder(record))
	}

	return orders, nil
}

func (r *PostgresOrderRepository) FindAdminOrderSensitiveByID(ctx context.Context, orderID int64) (*admindomain.AdminOrder, error) {
	record, err := r.queries.GetAdminOrderSensitiveByID(ctx, orderID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrOrderNotFound
		}
		return nil, err
	}

	return toDomainAdminOrderFromSensitive(record), nil
}

func (r *PostgresOrderRepository) ListExpiredPending(ctx context.Context, now time.Time, limit int) ([]domain.Order, error) {
	if limit <= 0 {
		limit = 100
	}

	records, err := r.queries.ListExpiredPendingOrders(ctx, db.ListExpiredPendingOrdersParams{
		ExpiresAt: Timestamp(now),
		Limit:     int32(limit),
	})
	if err != nil {
		return nil, err
	}

	orders := make([]domain.Order, 0, len(records))
	for _, record := range records {
		orders = append(orders, *toDomainOrder(record))
	}

	return orders, nil
}

func (r *PostgresOrderRepository) Save(ctx context.Context, order *domain.Order) error {
	if order.ID == 0 {
		reservation, err := r.queries.GetReservationByID(ctx, order.ReservationID)
		if err != nil {
			return err
		}

		return r.CreateFromReservation(ctx, order, toDomainReservation(reservation))
	}

	return r.queries.UpdateOrderStatus(ctx, db.UpdateOrderStatusParams{
		ID:        order.ID,
		Status:    int16(order.Status),
		PaidAt:    NullableTimestamp(orderPaidAt(order)),
		UpdatedAt: Timestamp(order.UpdatedAt),
	})
}

func (r *PostgresOrderRepository) UpdateStatus(ctx context.Context, order *domain.Order, expectedStatus domain.OrderStatus) error {
	rowsAffected, err := r.queries.UpdateOrderStatusIfCurrent(ctx, db.UpdateOrderStatusIfCurrentParams{
		ID:             order.ID,
		Status:         int16(order.Status),
		PaidAt:         NullableTimestamp(orderPaidAt(order)),
		UpdatedAt:      Timestamp(order.UpdatedAt),
		ExpectedStatus: int16(expectedStatus),
	})
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrResourceStateConflict
	}
	return nil
}

func (r *PostgresOrderRepository) CreateFromReservation(ctx context.Context, order *domain.Order, reservation *domain.Reservation) error {
	if order.ReservationID != reservation.ID {
		return ErrOrderReservationMismatch
	}

	record, err := r.queries.CreateOrder(ctx, db.CreateOrderParams{
		OrderNo:       order.OrderNo,
		ReservationID: order.ReservationID,
		ReservationNo: reservation.ReservationNo,
		EventID:       order.EventID,
		EventName:     reservation.EventName,
		SectionID:     order.SectionID,
		SectionName:   reservation.SectionName,
		UserID:        order.UserID,
		UserName:      reservation.UserName,
		Quantity:      int32(order.Quantity),
		UnitPrice:     order.UnitPrice,
		TotalAmount:   order.TotalAmount,
		Status:        int16(order.Status),
		ExpiresAt:     Timestamp(order.ExpiresAt),
		PaidAt:        NullableTimestamp(orderPaidAt(order)),
		CreatedAt:     Timestamp(order.CreatedAt),
		UpdatedAt:     Timestamp(order.UpdatedAt),
	})
	if err != nil {
		return err
	}

	*order = *toDomainOrder(record)
	return nil
}

func (r *PostgresPaymentRepository) Save(ctx context.Context, payment *domain.Payment) error {
	if payment.ID == 0 {
		order, err := r.queries.GetOrderByID(ctx, payment.OrderID)
		if err != nil {
			return err
		}

		return r.CreateFromOrder(ctx, payment, toDomainOrder(order))
	}

	return r.queries.UpdatePaymentStatus(ctx, db.UpdatePaymentStatusParams{
		ID:        payment.ID,
		Status:    int16(payment.Status),
		PaidAt:    NullableTimestamp(payment.PaidAt),
		FailedAt:  NullableTimestamp(payment.FailedAt),
		UpdatedAt: Timestamp(payment.UpdatedAt),
	})
}

func (r *PostgresPaymentRepository) CreateFromOrder(ctx context.Context, payment *domain.Payment, order *domain.Order) error {
	if payment.OrderID != order.ID {
		return ErrPaymentOrderMismatch
	}

	record, err := r.queries.CreatePayment(ctx, db.CreatePaymentParams{
		PaymentNo:     payment.PaymentNo,
		OrderID:       payment.OrderID,
		OrderNo:       order.OrderNo,
		ReservationID: order.ReservationID,
		EventID:       order.EventID,
		EventName:     order.EventName,
		UserID:        order.UserID,
		UserName:      order.UserName,
		Method:        payment.Method,
		Amount:        payment.Amount,
		Status:        int16(payment.Status),
		PaidAt:        NullableTimestamp(payment.PaidAt),
		FailedAt:      NullableTimestamp(payment.FailedAt),
		CreatedAt:     Timestamp(payment.CreatedAt),
		UpdatedAt:     Timestamp(payment.UpdatedAt),
	})
	if err != nil {
		return err
	}

	*payment = *toDomainPayment(record)
	return nil
}

func (r *PostgresPaymentRepository) FindByPaymentNo(ctx context.Context, paymentNo string) (*domain.Payment, error) {
	record, err := r.queries.GetPaymentByPaymentNo(ctx, paymentNo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPaymentNotFound
		}
		return nil, err
	}

	return toDomainPayment(record), nil
}

func (r *PostgresPaymentRepository) ListByUserID(ctx context.Context, userID int64) ([]domain.Payment, error) {
	records, err := r.queries.ListPaymentsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	payments := make([]domain.Payment, 0, len(records))
	for _, record := range records {
		payments = append(payments, *toDomainPayment(record))
	}

	return payments, nil
}

func (r *PostgresPaymentAttemptRepository) FindByMerchantTradeNo(ctx context.Context, merchantTradeNo string) (*domain.PaymentAttempt, error) {
	record, err := r.queries.GetPaymentAttemptByMerchantTradeNo(ctx, merchantTradeNo)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPaymentAttemptNotFound
		}
		return nil, err
	}

	return toDomainPaymentAttemptFromGetPaymentAttemptByMerchantTradeNo(record), nil
}

func (r *PostgresPaymentAttemptRepository) FindByIdempotencyKey(ctx context.Context, orderID int64, idempotencyKey string) (*domain.PaymentAttempt, error) {
	record, err := r.queries.GetPaymentAttemptByIdempotencyKey(ctx, db.GetPaymentAttemptByIdempotencyKeyParams{
		OrderID: orderID,
		IdempotencyKey: pgtype.Text{
			String: idempotencyKey,
			Valid:  true,
		},
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrPaymentAttemptNotFound
		}
		return nil, err
	}

	return toDomainPaymentAttemptFromGetPaymentAttemptByIdempotencyKey(record), nil
}

func (r *PostgresPaymentAttemptRepository) ListByOrderID(ctx context.Context, orderID int64) ([]domain.PaymentAttempt, error) {
	records, err := r.queries.ListPaymentAttemptsByOrderID(ctx, orderID)
	if err != nil {
		return nil, err
	}

	attempts := make([]domain.PaymentAttempt, 0, len(records))
	for _, record := range records {
		attempts = append(attempts, *toDomainPaymentAttemptFromListPaymentAttemptsByOrderID(record))
	}

	return attempts, nil
}

func (r *PostgresPaymentAttemptRepository) ListReconcileCandidates(ctx context.Context, now time.Time, cutoff time.Time, limit int, maxAttempts int) ([]domain.PaymentAttempt, error) {
	if limit <= 0 {
		limit = 100
	}
	if maxAttempts <= 0 {
		maxAttempts = 5
	}

	records, err := r.queries.ListPaymentAttemptsForReconciliation(ctx, db.ListPaymentAttemptsForReconciliationParams{
		MaxAttempts: int32(maxAttempts),
		Now:         Timestamp(now),
		Cutoff:      Timestamp(cutoff),
		LimitRows:   int32(limit),
	})
	if err != nil {
		return nil, err
	}

	attempts := make([]domain.PaymentAttempt, 0, len(records))
	for _, record := range records {
		attempts = append(attempts, *toDomainPaymentAttemptFromListPaymentAttemptsForReconciliation(record))
	}

	return attempts, nil
}

func (r *PostgresPaymentAttemptRepository) Save(ctx context.Context, attempt *domain.PaymentAttempt) error {
	if attempt.ID == 0 {
		record, err := r.queries.CreatePaymentAttempt(ctx, db.CreatePaymentAttemptParams{
			OrderID:            attempt.OrderID,
			PaymentID:          NullableInt8(attempt.PaymentID),
			IdempotencyKey:     NullableText(attempt.IdempotencyKey),
			Provider:           attempt.Provider,
			MerchantTradeNo:    attempt.MerchantTradeNo,
			ProviderTradeNo:    NullableText(attempt.ProviderTradeNo),
			Method:             attempt.Method,
			Amount:             attempt.Amount,
			Status:             int16(attempt.Status),
			RequestPayload:     attempt.RequestPayload,
			ResponsePayload:    attempt.ResponsePayload,
			CallbackPayload:    attempt.CallbackPayload,
			FailureReason:      NullableText(attempt.FailureReason),
			ExpiresAt:          NullableTimestamp(attempt.ExpiresAt),
			SucceededAt:        NullableTimestamp(attempt.SucceededAt),
			FailedAt:           NullableTimestamp(attempt.FailedAt),
			ReconcileAttempts:  int32(attempt.ReconcileAttempts),
			NextReconcileAt:    NullableTimestamp(attempt.NextReconcileAt),
			LastReconcileError: NullableText(attempt.LastReconcileError),
			CreatedAt:          Timestamp(attempt.CreatedAt),
		})
		if err != nil {
			if IsUniqueConstraintViolation(err) {
				return ErrUniqueConstraintViolation
			}
			return err
		}

		*attempt = *toDomainPaymentAttemptFromCreatePaymentAttempt(record)
		return nil
	}

	return r.queries.UpdatePaymentAttemptStatus(ctx, db.UpdatePaymentAttemptStatusParams{
		ID:                 attempt.ID,
		PaymentID:          NullableInt8(attempt.PaymentID),
		ProviderTradeNo:    NullableText(attempt.ProviderTradeNo),
		Status:             int16(attempt.Status),
		ResponsePayload:    attempt.ResponsePayload,
		CallbackPayload:    attempt.CallbackPayload,
		FailureReason:      NullableText(attempt.FailureReason),
		SucceededAt:        NullableTimestamp(attempt.SucceededAt),
		FailedAt:           NullableTimestamp(attempt.FailedAt),
		ReconcileAttempts:  int32(attempt.ReconcileAttempts),
		NextReconcileAt:    NullableTimestamp(attempt.NextReconcileAt),
		LastReconcileError: NullableText(attempt.LastReconcileError),
		UpdatedAt:          Timestamp(attempt.UpdatedAt),
	})
}

func (r *PostgresOutboxEventRepository) Create(ctx context.Context, event *domain.OutboxEvent) error {
	record, err := r.queries.CreateOutboxEvent(ctx, db.CreateOutboxEventParams{
		EventID:       event.EventID,
		EventType:     event.EventType,
		AggregateType: event.AggregateType,
		AggregateID:   event.AggregateID,
		Payload:       event.Payload,
		Status:        int16(event.Status),
		Attempts:      int32(event.Attempts),
		MaxAttempts:   int32(event.MaxAttempts),
		NextAttemptAt: NullableTimestamp(event.NextAttemptAt),
		LastError:     NullableText(event.LastError),
		PublishedAt:   NullableTimestamp(event.PublishedAt),
		CreatedAt:     Timestamp(event.CreatedAt),
	})
	if err != nil {
		return err
	}

	*event = *toDomainOutboxEvent(record)
	return nil
}

func (r *PostgresOutboxEventRepository) ListPending(ctx context.Context, now time.Time, limit int) ([]domain.OutboxEvent, error) {
	if limit <= 0 {
		limit = 100
	}
	records, err := r.queries.ListPendingOutboxEvents(ctx, db.ListPendingOutboxEventsParams{
		Now:       Timestamp(now),
		LimitRows: int32(limit),
	})
	if err != nil {
		return nil, err
	}

	events := make([]domain.OutboxEvent, 0, len(records))
	for _, record := range records {
		events = append(events, *toDomainOutboxEvent(record))
	}
	return events, nil
}

func (r *PostgresOutboxEventRepository) UpdatePublishState(ctx context.Context, event *domain.OutboxEvent) error {
	return r.queries.UpdateOutboxEventPublishState(ctx, db.UpdateOutboxEventPublishStateParams{
		ID:            event.ID,
		Status:        int16(event.Status),
		Attempts:      int32(event.Attempts),
		NextAttemptAt: NullableTimestamp(event.NextAttemptAt),
		LastError:     NullableText(event.LastError),
		PublishedAt:   NullableTimestamp(event.PublishedAt),
		UpdatedAt:     Timestamp(event.UpdatedAt),
	})
}

// IsUniqueConstraintViolation 辨識 PostgreSQL 唯一鍵衝突。
func IsUniqueConstraintViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func toDomainEventFromGetEventByID(record db.GetEventByIDRow) *domain.Event {
	return &domain.Event{
		ID:          record.ID,
		OrganizerID: record.OrganizerID,
		Name:        record.Name,
		StartAt:     record.StartAt.Time,
		EndAt:       record.EndAt.Time,
		SaleStartAt: record.SaleStartAt.Time,
		SaleEndAt:   record.SaleEndAt.Time,
		Venue:       record.Venue,
		Status:      domain.EventStatus(record.Status),
		Version:     record.Version,
		CreatedAt:   record.CreatedAt.Time,
		UpdatedAt:   record.UpdatedAt.Time,
	}
}

func toDomainEventFromListEvents(record db.ListEventsRow) *domain.Event {
	return &domain.Event{
		ID:          record.ID,
		OrganizerID: record.OrganizerID,
		Name:        record.Name,
		StartAt:     record.StartAt.Time,
		EndAt:       record.EndAt.Time,
		SaleStartAt: record.SaleStartAt.Time,
		SaleEndAt:   record.SaleEndAt.Time,
		Venue:       record.Venue,
		Status:      domain.EventStatus(record.Status),
		Version:     record.Version,
		CreatedAt:   record.CreatedAt.Time,
		UpdatedAt:   record.UpdatedAt.Time,
	}
}

func toDomainEventFromListAdminEvents(record db.ListAdminEventsRow) *domain.Event {
	event := &domain.Event{
		ID:          record.ID,
		OrganizerID: record.OrganizerID,
		Name:        record.Name,
		StartAt:     record.StartAt.Time,
		EndAt:       record.EndAt.Time,
		SaleStartAt: record.SaleStartAt.Time,
		SaleEndAt:   record.SaleEndAt.Time,
		Venue:       record.Venue,
		Status:      domain.EventStatus(record.Status),
		Version:     record.Version,
		CreatedAt:   record.CreatedAt.Time,
		UpdatedAt:   record.UpdatedAt.Time,
	}
	event.Organizer = toDomainOrganizerSummary(record.OrganizerID, record.OrganizerName, record.OrganizerStatus)
	return event
}

func toDomainEventFromGetAdminEventByID(record db.GetAdminEventByIDRow) *domain.Event {
	event := &domain.Event{
		ID:          record.ID,
		OrganizerID: record.OrganizerID,
		Name:        record.Name,
		StartAt:     record.StartAt.Time,
		EndAt:       record.EndAt.Time,
		SaleStartAt: record.SaleStartAt.Time,
		SaleEndAt:   record.SaleEndAt.Time,
		Venue:       record.Venue,
		Status:      domain.EventStatus(record.Status),
		Version:     record.Version,
		CreatedAt:   record.CreatedAt.Time,
		UpdatedAt:   record.UpdatedAt.Time,
	}
	event.Organizer = toDomainOrganizerSummary(record.OrganizerID, record.OrganizerName, record.OrganizerStatus)
	return event
}

func toDomainEventFromCreateEvent(record db.CreateEventRow) *domain.Event {
	return &domain.Event{
		ID:          record.ID,
		OrganizerID: record.OrganizerID,
		Name:        record.Name,
		StartAt:     record.StartAt.Time,
		EndAt:       record.EndAt.Time,
		SaleStartAt: record.SaleStartAt.Time,
		SaleEndAt:   record.SaleEndAt.Time,
		Venue:       record.Venue,
		Status:      domain.EventStatus(record.Status),
		Version:     record.Version,
		CreatedAt:   record.CreatedAt.Time,
		UpdatedAt:   record.UpdatedAt.Time,
	}
}

func toDomainOrganizerSummary(id int64, name pgtype.Text, status pgtype.Int2) *domain.Organizer {
	if !name.Valid {
		return nil
	}

	organizer := &domain.Organizer{
		ID:   id,
		Name: name.String,
	}
	if status.Valid {
		organizer.Status = domain.OrganizerStatus(status.Int16)
	}
	return organizer
}

func toDomainEventFromUpdateEvent(record db.UpdateEventRow) *domain.Event {
	return &domain.Event{
		ID:          record.ID,
		OrganizerID: record.OrganizerID,
		Name:        record.Name,
		Venue:       record.Venue,
		Status:      domain.EventStatus(record.Status),
		Version:     record.Version,
		StartAt:     record.StartAt.Time,
		EndAt:       record.EndAt.Time,
		SaleStartAt: record.SaleStartAt.Time,
		SaleEndAt:   record.SaleEndAt.Time,
		CreatedAt:   record.CreatedAt.Time,
		UpdatedAt:   record.UpdatedAt.Time,
	}
}

func newDomainSection(
	id int64,
	eventID int64,
	name string,
	price int64,
	totalQuantity int32,
	reservedQuantity int32,
	soldQuantity int32,
	purchaseLimit int32,
	status int16,
	version int64,
	createdAt pgtype.Timestamptz,
	updatedAt pgtype.Timestamptz,
) *domain.Section {
	return &domain.Section{
		ID:               id,
		EventID:          eventID,
		Name:             name,
		Price:            price,
		TotalQuantity:    int(totalQuantity),
		ReservedQuantity: int(reservedQuantity),
		SoldQuantity:     int(soldQuantity),
		PurchaseLimit:    int(purchaseLimit),
		Status:           domain.SectionStatus(status),
		Version:          version,
		CreatedAt:        createdAt.Time,
		UpdatedAt:        updatedAt.Time,
	}
}

func toDomainSectionFromGetSectionByEventAndID(record db.GetSectionByEventAndIDRow) *domain.Section {
	return newDomainSection(record.ID, record.EventID, record.SectionName, record.Price, record.TotalQuantity, record.ReservedQuantity, record.SoldQuantity, record.PurchaseLimit, record.Status, record.Version, record.CreatedAt, record.UpdatedAt)
}

func toDomainSectionFromListAllSections(record db.ListAllSectionsRow) *domain.Section {
	return newDomainSection(record.ID, record.EventID, record.SectionName, record.Price, record.TotalQuantity, record.ReservedQuantity, record.SoldQuantity, record.PurchaseLimit, record.Status, record.Version, record.CreatedAt, record.UpdatedAt)
}

func toDomainSectionFromListSectionsByEventID(record db.ListSectionsByEventIDRow) *domain.Section {
	return newDomainSection(record.ID, record.EventID, record.SectionName, record.Price, record.TotalQuantity, record.ReservedQuantity, record.SoldQuantity, record.PurchaseLimit, record.Status, record.Version, record.CreatedAt, record.UpdatedAt)
}

func toDomainSectionFromListAdminEventSections(record db.ListAdminEventSectionsRow) *domain.Section {
	return newDomainSection(record.ID, record.EventID, record.SectionName, record.Price, record.TotalQuantity, record.ReservedQuantity, record.SoldQuantity, record.PurchaseLimit, record.Status, record.Version, record.CreatedAt, record.UpdatedAt)
}

func toDomainSectionFromCreateSection(record db.CreateSectionRow) *domain.Section {
	return newDomainSection(record.ID, record.EventID, record.SectionName, record.Price, record.TotalQuantity, record.ReservedQuantity, record.SoldQuantity, record.PurchaseLimit, record.Status, record.Version, record.CreatedAt, record.UpdatedAt)
}

func toDomainSectionFromUpdateSection(record db.UpdateSectionRow) *domain.Section {
	return newDomainSection(record.ID, record.EventID, record.SectionName, record.Price, record.TotalQuantity, record.ReservedQuantity, record.SoldQuantity, record.PurchaseLimit, record.Status, record.Version, record.CreatedAt, record.UpdatedAt)
}

func toDomainSectionFromReserveSectionInventory(record db.ReserveSectionInventoryRow) *domain.Section {
	return newDomainSection(record.ID, record.EventID, record.SectionName, record.Price, record.TotalQuantity, record.ReservedQuantity, record.SoldQuantity, record.PurchaseLimit, record.Status, record.Version, record.CreatedAt, record.UpdatedAt)
}

func toDomainSectionFromReleaseSectionInventory(record db.ReleaseSectionInventoryRow) *domain.Section {
	return newDomainSection(record.ID, record.EventID, record.SectionName, record.Price, record.TotalQuantity, record.ReservedQuantity, record.SoldQuantity, record.PurchaseLimit, record.Status, record.Version, record.CreatedAt, record.UpdatedAt)
}

func toDomainSectionFromConfirmSectionSale(record db.ConfirmSectionSaleRow) *domain.Section {
	return newDomainSection(record.ID, record.EventID, record.SectionName, record.Price, record.TotalQuantity, record.ReservedQuantity, record.SoldQuantity, record.PurchaseLimit, record.Status, record.Version, record.CreatedAt, record.UpdatedAt)
}

func toDomainReservation(record db.Reservation) *domain.Reservation {
	return &domain.Reservation{
		ID:            record.ID,
		ReservationNo: record.ReservationNo,
		EventID:       record.EventID,
		EventName:     record.EventName,
		SectionID:     record.SectionID,
		SectionName:   record.SectionName,
		UserID:        record.UserID,
		UserName:      record.UserName,
		Quantity:      int(record.Quantity),
		UnitPrice:     record.UnitPrice,
		TotalAmount:   record.TotalAmount,
		Status:        domain.ReservationStatus(record.Status),
		ExpiresAt:     record.ExpiresAt.Time,
		CreatedAt:     record.CreatedAt.Time,
		UpdatedAt:     record.UpdatedAt.Time,
	}
}

func toDomainOrder(record db.Order) *domain.Order {
	return &domain.Order{
		ID:            record.ID,
		OrderNo:       record.OrderNo,
		ReservationNo: record.ReservationNo,
		UserID:        record.UserID,
		UserName:      record.UserName,
		EventID:       record.EventID,
		EventName:     record.EventName,
		SectionID:     record.SectionID,
		SectionName:   record.SectionName,
		ReservationID: record.ReservationID,
		Quantity:      int(record.Quantity),
		UnitPrice:     record.UnitPrice,
		TotalAmount:   record.TotalAmount,
		Status:        domain.OrderStatus(record.Status),
		ExpiresAt:     record.ExpiresAt.Time,
		CreatedAt:     record.CreatedAt.Time,
		UpdatedAt:     record.UpdatedAt.Time,
	}
}

func toDomainAdminOrder(record db.ListAdminOrdersRow) *admindomain.AdminOrder {
	order := &admindomain.AdminOrder{
		ID:            record.ID,
		OrderNo:       record.OrderNo,
		ReservationID: record.ReservationID,
		EventID:       record.EventID,
		EventName:     record.EventName,
		SectionID:     record.SectionID,
		SectionName:   record.SectionName,
		UserID:        record.UserID,
		UserName:      record.UserName,
		UserEmail:     record.UserEmail,
		Quantity:      int(record.Quantity),
		UnitPrice:     record.UnitPrice,
		TotalAmount:   record.TotalAmount,
		Status:        domain.OrderStatus(record.Status),
		ExpiresAt:     record.ExpiresAt.Time,
		CreatedAt:     record.CreatedAt.Time,
		UpdatedAt:     record.UpdatedAt.Time,
	}

	if record.PaidAt.Valid {
		paidAt := record.PaidAt.Time
		order.PaidAt = &paidAt
	}

	return order
}

func toDomainAdminOrderFromSensitive(record db.GetAdminOrderSensitiveByIDRow) *admindomain.AdminOrder {
	order := &admindomain.AdminOrder{
		ID:            record.ID,
		OrderNo:       record.OrderNo,
		ReservationID: record.ReservationID,
		EventID:       record.EventID,
		EventName:     record.EventName,
		SectionID:     record.SectionID,
		SectionName:   record.SectionName,
		UserID:        record.UserID,
		UserName:      record.UserName,
		UserEmail:     record.UserEmail,
		Quantity:      int(record.Quantity),
		UnitPrice:     record.UnitPrice,
		TotalAmount:   record.TotalAmount,
		Status:        domain.OrderStatus(record.Status),
		ExpiresAt:     record.ExpiresAt.Time,
		CreatedAt:     record.CreatedAt.Time,
		UpdatedAt:     record.UpdatedAt.Time,
	}

	if record.PaidAt.Valid {
		paidAt := record.PaidAt.Time
		order.PaidAt = &paidAt
	}

	return order
}

func toDomainPayment(record db.Payment) *domain.Payment {
	payment := &domain.Payment{
		ID:        record.ID,
		OrderID:   record.OrderID,
		PaymentNo: record.PaymentNo,
		Method:    record.Method,
		Amount:    record.Amount,
		Status:    domain.PaymentStatus(record.Status),
		CreatedAt: record.CreatedAt.Time,
		UpdatedAt: record.UpdatedAt.Time,
	}

	if record.PaidAt.Valid {
		paidAt := record.PaidAt.Time
		payment.PaidAt = &paidAt
	}

	if record.FailedAt.Valid {
		failedAt := record.FailedAt.Time
		payment.FailedAt = &failedAt
	}

	return payment
}

func newDomainPaymentAttempt(
	id int64,
	orderID int64,
	paymentID pgtype.Int8,
	idempotencyKey pgtype.Text,
	provider string,
	merchantTradeNo string,
	providerTradeNo pgtype.Text,
	method string,
	amount int64,
	status int16,
	requestPayload []byte,
	responsePayload []byte,
	callbackPayload []byte,
	failureReason pgtype.Text,
	expiresAt pgtype.Timestamptz,
	succeededAt pgtype.Timestamptz,
	failedAt pgtype.Timestamptz,
	reconcileAttempts int32,
	nextReconcileAt pgtype.Timestamptz,
	lastReconcileError pgtype.Text,
	createdAt pgtype.Timestamptz,
	updatedAt pgtype.Timestamptz,
) *domain.PaymentAttempt {
	attempt := &domain.PaymentAttempt{
		ID:                id,
		OrderID:           orderID,
		Provider:          provider,
		MerchantTradeNo:   merchantTradeNo,
		Method:            method,
		Amount:            amount,
		Status:            domain.PaymentAttemptStatus(status),
		RequestPayload:    requestPayload,
		ResponsePayload:   responsePayload,
		CallbackPayload:   callbackPayload,
		ReconcileAttempts: int(reconcileAttempts),
		CreatedAt:         createdAt.Time,
		UpdatedAt:         updatedAt.Time,
	}

	if paymentID.Valid {
		value := paymentID.Int64
		attempt.PaymentID = &value
	}
	if idempotencyKey.Valid {
		value := idempotencyKey.String
		attempt.IdempotencyKey = &value
	}
	if providerTradeNo.Valid {
		value := providerTradeNo.String
		attempt.ProviderTradeNo = &value
	}
	if failureReason.Valid {
		value := failureReason.String
		attempt.FailureReason = &value
	}
	if expiresAt.Valid {
		value := expiresAt.Time
		attempt.ExpiresAt = &value
	}
	if succeededAt.Valid {
		value := succeededAt.Time
		attempt.SucceededAt = &value
	}
	if failedAt.Valid {
		value := failedAt.Time
		attempt.FailedAt = &value
	}
	if nextReconcileAt.Valid {
		value := nextReconcileAt.Time
		attempt.NextReconcileAt = &value
	}
	if lastReconcileError.Valid {
		value := lastReconcileError.String
		attempt.LastReconcileError = &value
	}

	return attempt
}

func toDomainPaymentAttemptFromCreatePaymentAttempt(record db.CreatePaymentAttemptRow) *domain.PaymentAttempt {
	return newDomainPaymentAttempt(record.ID, record.OrderID, record.PaymentID, record.IdempotencyKey, record.Provider, record.MerchantTradeNo, record.ProviderTradeNo, record.Method, record.Amount, record.Status, record.RequestPayload, record.ResponsePayload, record.CallbackPayload, record.FailureReason, record.ExpiresAt, record.SucceededAt, record.FailedAt, record.ReconcileAttempts, record.NextReconcileAt, record.LastReconcileError, record.CreatedAt, record.UpdatedAt)
}

func toDomainPaymentAttemptFromGetPaymentAttemptByMerchantTradeNo(record db.GetPaymentAttemptByMerchantTradeNoRow) *domain.PaymentAttempt {
	return newDomainPaymentAttempt(record.ID, record.OrderID, record.PaymentID, record.IdempotencyKey, record.Provider, record.MerchantTradeNo, record.ProviderTradeNo, record.Method, record.Amount, record.Status, record.RequestPayload, record.ResponsePayload, record.CallbackPayload, record.FailureReason, record.ExpiresAt, record.SucceededAt, record.FailedAt, record.ReconcileAttempts, record.NextReconcileAt, record.LastReconcileError, record.CreatedAt, record.UpdatedAt)
}

func toDomainPaymentAttemptFromGetPaymentAttemptByIdempotencyKey(record db.GetPaymentAttemptByIdempotencyKeyRow) *domain.PaymentAttempt {
	return newDomainPaymentAttempt(record.ID, record.OrderID, record.PaymentID, record.IdempotencyKey, record.Provider, record.MerchantTradeNo, record.ProviderTradeNo, record.Method, record.Amount, record.Status, record.RequestPayload, record.ResponsePayload, record.CallbackPayload, record.FailureReason, record.ExpiresAt, record.SucceededAt, record.FailedAt, record.ReconcileAttempts, record.NextReconcileAt, record.LastReconcileError, record.CreatedAt, record.UpdatedAt)
}

func toDomainPaymentAttemptFromListPaymentAttemptsByOrderID(record db.ListPaymentAttemptsByOrderIDRow) *domain.PaymentAttempt {
	return newDomainPaymentAttempt(record.ID, record.OrderID, record.PaymentID, record.IdempotencyKey, record.Provider, record.MerchantTradeNo, record.ProviderTradeNo, record.Method, record.Amount, record.Status, record.RequestPayload, record.ResponsePayload, record.CallbackPayload, record.FailureReason, record.ExpiresAt, record.SucceededAt, record.FailedAt, record.ReconcileAttempts, record.NextReconcileAt, record.LastReconcileError, record.CreatedAt, record.UpdatedAt)
}

func toDomainPaymentAttemptFromListPaymentAttemptsForReconciliation(record db.ListPaymentAttemptsForReconciliationRow) *domain.PaymentAttempt {
	return newDomainPaymentAttempt(record.ID, record.OrderID, record.PaymentID, record.IdempotencyKey, record.Provider, record.MerchantTradeNo, record.ProviderTradeNo, record.Method, record.Amount, record.Status, record.RequestPayload, record.ResponsePayload, record.CallbackPayload, record.FailureReason, record.ExpiresAt, record.SucceededAt, record.FailedAt, record.ReconcileAttempts, record.NextReconcileAt, record.LastReconcileError, record.CreatedAt, record.UpdatedAt)
}

func toDomainOutboxEvent(record db.OutboxEvent) *domain.OutboxEvent {
	event := &domain.OutboxEvent{
		ID:            record.ID,
		EventID:       record.EventID,
		EventType:     record.EventType,
		AggregateType: record.AggregateType,
		AggregateID:   record.AggregateID,
		Payload:       record.Payload,
		Status:        domain.OutboxEventStatus(record.Status),
		Attempts:      int(record.Attempts),
		MaxAttempts:   int(record.MaxAttempts),
		CreatedAt:     record.CreatedAt.Time,
		UpdatedAt:     record.UpdatedAt.Time,
	}
	if record.NextAttemptAt.Valid {
		nextAttemptAt := record.NextAttemptAt.Time
		event.NextAttemptAt = &nextAttemptAt
	}
	if record.LastError.Valid {
		lastError := record.LastError.String
		event.LastError = &lastError
	}
	if record.PublishedAt.Valid {
		publishedAt := record.PublishedAt.Time
		event.PublishedAt = &publishedAt
	}
	return event
}

// Timestamp 將時間轉成 PostgreSQL 時間戳記。
func Timestamp(value time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{
		Time:  value,
		Valid: !value.IsZero(),
	}
}

// NullableTimestamp 將可空的時間轉成 PostgreSQL 時間戳記。
func NullableTimestamp(value *time.Time) pgtype.Timestamptz {
	if value == nil {
		return pgtype.Timestamptz{}
	}

	return pgtype.Timestamptz{
		Time:  *value,
		Valid: true,
	}
}

// NullableInt8 將可空的整數轉成 PostgreSQL bigint。
func NullableInt8(value *int64) pgtype.Int8 {
	if value == nil {
		return pgtype.Int8{}
	}

	return pgtype.Int8{
		Int64: *value,
		Valid: true,
	}
}

// NullableText 將可空的字串轉成 PostgreSQL 文字。
func NullableText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}

	return pgtype.Text{
		String: *value,
		Valid:  true,
	}
}

func orderPaidAt(order *domain.Order) *time.Time {
	if order.Status != domain.OrderStatusPaid {
		return nil
	}

	paidAt := order.UpdatedAt
	return &paidAt
}

func buildReservationNo(userID int64) string {
	return fmt.Sprintf("RSV-%d-%d", userID, time.Now().UnixNano())
}
