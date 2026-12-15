package controller

import (
	"time"

	admindomain "buy-ticket/api-bgmanage/domain"
	"buy-ticket/api-bgmanage/service"
	"buy-ticket/internal/domain"
	"buy-ticket/internal/httpapi"
)

type AdminLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type RevealSensitiveRequest struct {
	Reason string `json:"reason"`
}

type CreateAdminUserRequest struct {
	OrganizerID *int64 `json:"organizer_id,omitempty"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	Role        string `json:"role"`
}

type UpdateAdminUserRequest struct {
	ExpectedVersion *int64  `json:"expected_version"`
	OrganizerID     *int64  `json:"organizer_id,omitempty"`
	Name            *string `json:"name,omitempty"`
	Email           *string `json:"email,omitempty"`
	Password        *string `json:"password,omitempty"`
	Role            *string `json:"role,omitempty"`
	Status          *int8   `json:"status,omitempty"`
}

type CreateOrganizerRequest struct {
	Name string `json:"name"`
}

type UpdateOrganizerRequest struct {
	ExpectedVersion *int64  `json:"expected_version"`
	Name            *string `json:"name,omitempty"`
	Status          *int8   `json:"status,omitempty"`
}

type CreateAdminEventRequest struct {
	OrganizerID int64  `json:"organizer_id,omitempty"`
	Name        string `json:"name"`
	Venue       string `json:"venue"`
	Status      int8   `json:"status,omitempty"`
	StartAt     string `json:"start_at"`
	EndAt       string `json:"end_at"`
	SaleStartAt string `json:"sale_start_at"`
	SaleEndAt   string `json:"sale_end_at"`
}

type UpdateAdminEventRequest struct {
	ExpectedVersion *int64  `json:"expected_version"`
	OrganizerID     *int64  `json:"organizer_id,omitempty"`
	Name            *string `json:"name,omitempty"`
	Venue           *string `json:"venue,omitempty"`
	Status          *int8   `json:"status,omitempty"`
	StartAt         *string `json:"start_at,omitempty"`
	EndAt           *string `json:"end_at,omitempty"`
	SaleStartAt     *string `json:"sale_start_at,omitempty"`
	SaleEndAt       *string `json:"sale_end_at,omitempty"`
}

type CreateAdminSectionRequest struct {
	Name          string `json:"name"`
	Price         int64  `json:"price"`
	TotalQuantity int    `json:"total_quantity"`
	PurchaseLimit int    `json:"purchase_limit"`
	Status        int8   `json:"status,omitempty"`
}

type UpdateAdminSectionRequest struct {
	ExpectedVersion *int64  `json:"expected_version"`
	Name            *string `json:"name,omitempty"`
	Price           *int64  `json:"price,omitempty"`
	TotalQuantity   *int    `json:"total_quantity,omitempty"`
	PurchaseLimit   *int    `json:"purchase_limit,omitempty"`
	Status          *int8   `json:"status,omitempty"`
}

type AdminUserResponse struct {
	ID          int64  `json:"id"`
	OrganizerID *int64 `json:"organizer_id,omitempty"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Role        string `json:"role"`
	Status      string `json:"status"`
	Version     int64  `json:"version"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type OrganizerResponse struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	Version   int64  `json:"version"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type AdminReferenceResponse struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type AdminTargetReferenceResponse struct {
	ID   int64  `json:"id"`
	Type string `json:"type"`
	Name string `json:"name,omitempty"`
}

type AdminEventResponse struct {
	ID          int64                   `json:"id"`
	OrganizerID int64                   `json:"organizer_id"`
	Organizer   *AdminReferenceResponse `json:"organizer,omitempty"`
	Name        string                  `json:"name"`
	Venue       string                  `json:"venue"`
	Status      string                  `json:"status"`
	StartAt     string                  `json:"start_at"`
	EndAt       string                  `json:"end_at"`
	SaleStartAt string                  `json:"sale_start_at"`
	SaleEndAt   string                  `json:"sale_end_at"`
	Version     int64                   `json:"version"`
	CreatedAt   string                  `json:"created_at"`
	UpdatedAt   string                  `json:"updated_at"`
}

type AdminSectionResponse struct {
	ID                int64  `json:"id"`
	EventID           int64  `json:"event_id"`
	Name              string `json:"name"`
	Price             int64  `json:"price"`
	TotalQuantity     int    `json:"total_quantity"`
	ReservedQuantity  int    `json:"reserved_quantity"`
	SoldQuantity      int    `json:"sold_quantity"`
	AvailableQuantity int    `json:"available_quantity"`
	PurchaseLimit     int    `json:"purchase_limit"`
	Status            string `json:"status"`
	Version           int64  `json:"version"`
	CreatedAt         string `json:"created_at"`
	UpdatedAt         string `json:"updated_at"`
}

type AdminOrderListResponse struct {
	Items      []AdminOrderResponse     `json:"items"`
	NextCursor *AdminOrderListCursorDTO `json:"next_cursor,omitempty"`
}

type AdminOrderListCursorDTO struct {
	CreatedAt string `json:"created_at"`
	ID        int64  `json:"id"`
}

type AdminAuditLogListResponse struct {
	Items      []AdminAuditLogResponse `json:"items"`
	NextCursor *AdminAuditLogCursorDTO `json:"next_cursor,omitempty"`
}

type AdminAuditLogCursorDTO struct {
	CreatedAt string `json:"created_at"`
	ID        int64  `json:"id"`
}

type AdminAuditLogResponse struct {
	ID          int64                         `json:"id"`
	AdminUserID int64                         `json:"admin_user_id"`
	AdminUser   *AdminReferenceResponse       `json:"admin_user,omitempty"`
	Action      string                        `json:"action"`
	TargetType  string                        `json:"target_type"`
	TargetID    int64                         `json:"target_id"`
	Target      *AdminTargetReferenceResponse `json:"target,omitempty"`
	Reason      *string                       `json:"reason,omitempty"`
	IPAddress   *string                       `json:"ip_address,omitempty"`
	UserAgent   *string                       `json:"user_agent,omitempty"`
	CreatedAt   string                        `json:"created_at"`
}

type AdminOrderResponse struct {
	ID            int64   `json:"id"`
	OrderNo       string  `json:"order_no"`
	ReservationID int64   `json:"reservation_id"`
	EventID       int64   `json:"event_id"`
	EventName     string  `json:"event_name"`
	SectionID     int64   `json:"section_id"`
	SectionName   string  `json:"section_name"`
	UserID        int64   `json:"user_id"`
	UserName      string  `json:"user_name"`
	UserEmail     string  `json:"user_email"`
	Quantity      int     `json:"quantity"`
	UnitPrice     int64   `json:"unit_price"`
	TotalAmount   int64   `json:"total_amount"`
	Status        string  `json:"status"`
	ExpiresAt     string  `json:"expires_at"`
	PaidAt        *string `json:"paid_at,omitempty"`
	CreatedAt     string  `json:"created_at"`
	UpdatedAt     string  `json:"updated_at"`
}

type AdminOrderSensitiveResponse struct {
	OrderID   int64  `json:"order_id"`
	OrderNo   string `json:"order_no"`
	UserID    int64  `json:"user_id"`
	UserName  string `json:"user_name"`
	UserEmail string `json:"user_email"`
}

func newAdminUserResponse(adminUser *admindomain.AdminUser) AdminUserResponse {
	return AdminUserResponse{
		ID:          adminUser.ID,
		OrganizerID: adminUser.OrganizerID,
		Name:        adminUser.Name,
		Email:       adminUser.Email,
		Role:        string(adminUser.Role),
		Status:      adminUserStatusText(adminUser.Status),
		Version:     adminUser.Version,
		CreatedAt:   adminUser.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   adminUser.UpdatedAt.Format(time.RFC3339),
	}
}

func newAdminUserResponses(adminUsers []admindomain.AdminUser) []AdminUserResponse {
	response := make([]AdminUserResponse, 0, len(adminUsers))
	for _, adminUser := range adminUsers {
		adminUser := adminUser
		response = append(response, newAdminUserResponse(&adminUser))
	}
	return response
}

func newOrganizerResponse(organizer *domain.Organizer) OrganizerResponse {
	return OrganizerResponse{
		ID:        organizer.ID,
		Name:      organizer.Name,
		Status:    organizerStatusText(organizer.Status),
		Version:   organizer.Version,
		CreatedAt: organizer.CreatedAt.Format(time.RFC3339),
		UpdatedAt: organizer.UpdatedAt.Format(time.RFC3339),
	}
}

func newOrganizerResponses(organizers []domain.Organizer) []OrganizerResponse {
	response := make([]OrganizerResponse, 0, len(organizers))
	for _, organizer := range organizers {
		organizer := organizer
		response = append(response, newOrganizerResponse(&organizer))
	}
	return response
}

func newAdminEventResponse(event domain.Event) AdminEventResponse {
	response := AdminEventResponse{
		ID:          event.ID,
		OrganizerID: event.OrganizerID,
		Name:        event.Name,
		Venue:       event.Venue,
		Status:      httpapi.EventStatusText(event.Status),
		StartAt:     event.StartAt.Format(time.RFC3339),
		EndAt:       event.EndAt.Format(time.RFC3339),
		SaleStartAt: event.SaleStartAt.Format(time.RFC3339),
		SaleEndAt:   event.SaleEndAt.Format(time.RFC3339),
		Version:     event.Version,
		CreatedAt:   event.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   event.UpdatedAt.Format(time.RFC3339),
	}
	if event.Organizer != nil {
		response.Organizer = &AdminReferenceResponse{
			ID:   event.Organizer.ID,
			Name: event.Organizer.Name,
		}
	}
	return response
}

func newAdminEventResponses(events []domain.Event) []AdminEventResponse {
	response := make([]AdminEventResponse, 0, len(events))
	for _, event := range events {
		response = append(response, newAdminEventResponse(event))
	}
	return response
}

func newAdminSectionResponse(section domain.Section) AdminSectionResponse {
	return AdminSectionResponse{
		ID:                section.ID,
		EventID:           section.EventID,
		Name:              section.Name,
		Price:             section.Price,
		TotalQuantity:     section.TotalQuantity,
		ReservedQuantity:  section.ReservedQuantity,
		SoldQuantity:      section.SoldQuantity,
		AvailableQuantity: section.AvailableQuantity(),
		PurchaseLimit:     section.PurchaseLimit,
		Status:            httpapi.SectionStatusText(section.Status),
		Version:           section.Version,
		CreatedAt:         section.CreatedAt.Format(time.RFC3339),
		UpdatedAt:         section.UpdatedAt.Format(time.RFC3339),
	}
}

func newAdminSectionResponses(sections []domain.Section) []AdminSectionResponse {
	response := make([]AdminSectionResponse, 0, len(sections))
	for _, section := range sections {
		response = append(response, newAdminSectionResponse(section))
	}
	return response
}

func newAdminOrderListResponse(orders []admindomain.AdminOrder, hasNext bool) AdminOrderListResponse {
	items := make([]AdminOrderResponse, 0, len(orders))
	for _, order := range orders {
		items = append(items, newAdminOrderResponse(order))
	}

	response := AdminOrderListResponse{
		Items: items,
	}
	if hasNext && len(orders) > 0 {
		lastOrder := orders[len(orders)-1]
		response.NextCursor = &AdminOrderListCursorDTO{
			CreatedAt: lastOrder.CreatedAt.Format(time.RFC3339),
			ID:        lastOrder.ID,
		}
	}

	return response
}

func newAdminOrderResponse(order admindomain.AdminOrder) AdminOrderResponse {
	response := AdminOrderResponse{
		ID:            order.ID,
		OrderNo:       order.OrderNo,
		ReservationID: order.ReservationID,
		EventID:       order.EventID,
		EventName:     order.EventName,
		SectionID:     order.SectionID,
		SectionName:   order.SectionName,
		UserID:        order.UserID,
		UserName:      service.MaskName(order.UserName),
		UserEmail:     service.MaskEmail(order.UserEmail),
		Quantity:      order.Quantity,
		UnitPrice:     order.UnitPrice,
		TotalAmount:   order.TotalAmount,
		Status:        httpapi.OrderStatusText(order.Status),
		ExpiresAt:     order.ExpiresAt.Format(time.RFC3339),
		CreatedAt:     order.CreatedAt.Format(time.RFC3339),
		UpdatedAt:     order.UpdatedAt.Format(time.RFC3339),
	}

	if order.PaidAt != nil {
		paidAt := order.PaidAt.Format(time.RFC3339)
		response.PaidAt = &paidAt
	}

	return response
}

func newAdminOrderSensitiveResponse(order *admindomain.AdminOrder) AdminOrderSensitiveResponse {
	return AdminOrderSensitiveResponse{
		OrderID:   order.ID,
		OrderNo:   order.OrderNo,
		UserID:    order.UserID,
		UserName:  order.UserName,
		UserEmail: order.UserEmail,
	}
}

func newAdminAuditLogListResponse(logs []admindomain.AdminAuditLog, hasNext bool) AdminAuditLogListResponse {
	items := make([]AdminAuditLogResponse, 0, len(logs))
	for _, log := range logs {
		items = append(items, newAdminAuditLogResponse(log))
	}

	response := AdminAuditLogListResponse{
		Items: items,
	}
	if hasNext && len(logs) > 0 {
		lastLog := logs[len(logs)-1]
		response.NextCursor = &AdminAuditLogCursorDTO{
			CreatedAt: lastLog.CreatedAt.Format(time.RFC3339),
			ID:        lastLog.ID,
		}
	}

	return response
}

func newAdminAuditLogResponse(log admindomain.AdminAuditLog) AdminAuditLogResponse {
	response := AdminAuditLogResponse{
		ID:          log.ID,
		AdminUserID: log.AdminUserID,
		Action:      log.Action,
		TargetType:  log.TargetType,
		TargetID:    log.TargetID,
		Reason:      log.Reason,
		UserAgent:   log.UserAgent,
		CreatedAt:   log.CreatedAt.Format(time.RFC3339),
	}
	if log.AdminUser != nil {
		response.AdminUser = &AdminReferenceResponse{
			ID:   log.AdminUser.ID,
			Name: log.AdminUser.Name,
		}
	}
	response.Target = &AdminTargetReferenceResponse{
		ID:   log.TargetID,
		Type: log.TargetType,
	}
	if log.TargetName != nil {
		response.Target.Name = *log.TargetName
	}

	if log.IPAddress != nil {
		maskedIP := service.MaskIP(*log.IPAddress)
		response.IPAddress = &maskedIP
	}

	return response
}
