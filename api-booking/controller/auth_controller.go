package controller

import (
	"net/http"
	"time"

	"buy-ticket/api-booking/service"
	"buy-ticket/internal/apperror"
	"buy-ticket/internal/httpapi"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
)

const sessionCookieName = "buy_ticket_session"

type AuthController struct {
	AuthService  *service.AuthService
	SessionStore session.SessionStore
	SessionTTL   time.Duration
}

func NewAuthController(authService *service.AuthService, sessionStore session.SessionStore, sessionTTL time.Duration) *AuthController {
	return &AuthController{
		AuthService:  authService,
		SessionStore: sessionStore,
		SessionTTL:   sessionTTL,
	}
}

func (c *AuthController) Register(ctx *gin.Context) {
	var request RegisterRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	user, err := c.AuthService.Register(ctx.Request.Context(), service.RegisterInput{
		Name:     request.Name,
		Email:    request.Email,
		Password: request.Password,
	})
	if err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	token, err := c.SessionStore.Create(ctx.Request.Context(), session.SessionKindUser, user.ID, c.SessionTTL)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusInternalServerError, err)
		return
	}

	writeSessionCookie(ctx, token, c.SessionTTL)
	ctx.JSON(http.StatusCreated, newUserResponse(user))
}

func (c *AuthController) Login(ctx *gin.Context) {
	var request LoginRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	user, err := c.AuthService.Login(ctx.Request.Context(), service.LoginInput{
		Email:    request.Email,
		Password: request.Password,
	})
	if err != nil {
		httpapi.WriteError(ctx, http.StatusUnauthorized, err)
		return
	}

	token, err := c.SessionStore.Create(ctx.Request.Context(), session.SessionKindUser, user.ID, c.SessionTTL)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusInternalServerError, err)
		return
	}

	writeSessionCookie(ctx, token, c.SessionTTL)
	ctx.JSON(http.StatusOK, newUserResponse(user))
}

func (c *AuthController) Logout(ctx *gin.Context) {
	if token, err := ctx.Cookie(sessionCookieName); err == nil && token != "" {
		_ = c.SessionStore.Delete(ctx.Request.Context(), session.SessionKindUser, token)
	}
	clearSessionCookie(ctx)
	ctx.Status(http.StatusNoContent)
}

func (c *AuthController) Me(ctx *gin.Context) {
	userID, ok := CurrentUserID(ctx)
	if !ok {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}

	user, err := c.AuthService.GetMe(ctx.Request.Context(), userID)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusUnauthorized, apperror.ErrUnauthorized)
		return
	}
	ctx.JSON(http.StatusOK, newUserResponse(user))
}

func writeSessionCookie(ctx *gin.Context, token string, ttl time.Duration) {
	maxAge := int(ttl.Seconds())
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(sessionCookieName, token, maxAge, "/", "", false, true)
}

func clearSessionCookie(ctx *gin.Context) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(sessionCookieName, "", -1, "/", "", false, true)
}
