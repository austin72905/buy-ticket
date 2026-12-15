package controller

import (
	"net/http"

	"buy-ticket/api-bgmanage/domain"
	"buy-ticket/api-bgmanage/service"
	"buy-ticket/internal/apperror"
	"buy-ticket/internal/httpapi"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
)

const currentAdminContextKey = "current_admin"

func AttachCurrentAdmin(adminAuthService *service.AdminAuthService, sessionStore session.SessionStore) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		token, err := ctx.Cookie(adminSessionCookieName)
		if err != nil || token == "" {
			ctx.Next()
			return
		}

		adminUserID, sessionErr := sessionStore.Get(ctx.Request.Context(), session.SessionKindAdmin, token)
		if sessionErr != nil {
			ctx.Next()
			return
		}

		adminUser, serviceErr := adminAuthService.GetMe(ctx.Request.Context(), adminUserID)
		if serviceErr == nil {
			ctx.Set(currentAdminContextKey, adminUser)
		}

		ctx.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if _, ok := CurrentAdmin(ctx); !ok {
			httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

func RequireAdminRole(roles ...domain.AdminRole) gin.HandlerFunc {
	allowed := make(map[domain.AdminRole]struct{}, len(roles))
	for _, role := range roles {
		allowed[role] = struct{}{}
	}

	return func(ctx *gin.Context) {
		adminUser, ok := CurrentAdmin(ctx)
		if !ok {
			httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
			ctx.Abort()
			return
		}

		if _, exists := allowed[adminUser.Role]; !exists {
			httpapi.WriteError(ctx, http.StatusForbidden, service.ErrForbidden)
			ctx.Abort()
			return
		}

		ctx.Next()
	}
}

func CurrentAdmin(ctx *gin.Context) (*domain.AdminUser, bool) {
	value, exists := ctx.Get(currentAdminContextKey)
	if !exists {
		return nil, false
	}

	adminUser, ok := value.(*domain.AdminUser)
	return adminUser, ok
}
