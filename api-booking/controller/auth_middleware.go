package controller

import (
	"net/http"

	"buy-ticket/api-booking/domain"
	"buy-ticket/api-booking/service"
	"buy-ticket/internal/apperror"
	"buy-ticket/internal/httpapi"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
)

const currentUserContextKey = "current_user"

func AttachCurrentUser(authService *service.AuthService, sessionStore session.SessionStore) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, err := ctx.Cookie(sessionCookieName)
		if err != nil || token == "" {
			ctx.Next()
			return
		}

		userID, sessionErr := sessionStore.Get(ctx.Request.Context(), session.SessionKindUser, token)
		if sessionErr != nil {
			ctx.Next()
			return
		}

		user, serviceErr := authService.GetMe(ctx.Request.Context(), userID)
		if serviceErr == nil {
			ctx.Set(currentUserContextKey, user)
		}

		ctx.Next()
	}
}

func RequireAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if _, ok := CurrentUser(ctx); !ok {
			httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

func CurrentUser(ctx *gin.Context) (*domain.User, bool) {
	value, exists := ctx.Get(currentUserContextKey)
	if !exists {
		return nil, false
	}

	user, ok := value.(*domain.User)
	return user, ok
}
