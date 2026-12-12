package apperror

import "errors"

// ErrUnauthorized 表示操作需要登入，回應代碼由呼叫端的 HTTP 狀態決定。
var ErrUnauthorized = errors.New("unauthorized")

type codedError struct {
	code    string
	message string
}

func (e *codedError) Error() string {
	return e.message
}

// New 建立帶有固定應用程式錯誤代碼的錯誤。
func New(code, message string) error {
	return &codedError{code: code, message: message}
}

// Code 取得錯誤的應用程式代碼，支援包裝過的錯誤。
func Code(err error) string {
	var target *codedError
	if errors.As(err, &target) {
		return target.code
	}
	return ""
}
