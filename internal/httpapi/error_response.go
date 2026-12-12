package httpapi

// ErrorResponse 是 API 共用的錯誤回應。
type ErrorResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id,omitempty"`
} // @name controller.ErrorResponse
