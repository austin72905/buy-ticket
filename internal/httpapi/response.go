package httpapi

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// WriteError 回傳共用的 JSON 錯誤格式，並保留請求識別碼。
func WriteError(ctx *gin.Context, statusCode int, err error) {
	appErr := newAppError(statusCode, err)
	appErr.RequestID = requestID(ctx)
	ctx.Set(contextErrorCodeKey, appErr.Code)
	ctx.Set(contextErrorMessageKey, appErr.Message)
	ctx.JSON(appErr.HTTPStatus, ErrorResponse{
		Code:      appErr.Code,
		Message:   appErr.Message,
		RequestID: appErr.RequestID,
	})
}

// ParseInt64Param 讀取整數路徑參數，格式錯誤時回傳 HTTP 400。
func ParseInt64Param(ctx *gin.Context, key string) (int64, bool) {
	value, err := strconv.ParseInt(ctx.Param(key), 10, 64)
	if err != nil {
		WriteError(ctx, http.StatusBadRequest, err)
		return 0, false
	}

	return value, true
}
