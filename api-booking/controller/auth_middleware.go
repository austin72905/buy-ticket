package controller

import (
	"net/http"

	"buy-ticket/internal/apperror"
	"buy-ticket/internal/httpapi"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
)

const currentUserIDKey = "current_user_id"

// RequireAuth 驗證會員是否登入，僅將會員編號存入請求上下文。
func RequireAuth(sessions session.SessionStore) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, err := ctx.Cookie(sessionCookieName)
		if err != nil || token == "" {
			httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
			ctx.Abort()
			return
		}

		userID, err := sessions.Get(ctx.Request.Context(), session.SessionKindUser, token)
		if err != nil || userID <= 0 {
			httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
			ctx.Abort()
			return
		}

		ctx.Set(currentUserIDKey, userID)
		ctx.Next()
	}
}

// CurrentUserID 取得已通過驗證的會員編號。
func CurrentUserID(ctx *gin.Context) (int64, bool) {
	userID := ctx.GetInt64(currentUserIDKey)
	return userID, userID > 0
}
