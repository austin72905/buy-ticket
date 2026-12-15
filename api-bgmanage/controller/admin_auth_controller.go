package controller

import (
	"net/http"
	"time"

	"buy-ticket/api-bgmanage/service"
	"buy-ticket/internal/httpapi"
	"buy-ticket/internal/session"

	"github.com/gin-gonic/gin"
)

const adminSessionCookieName = "buy_ticket_admin_session"

type AdminAuthController struct {
	AdminAuthService *service.AdminAuthService
	SessionStore     session.SessionStore
	SessionTTL       time.Duration
}

func NewAdminAuthController(adminAuthService *service.AdminAuthService, sessionStore session.SessionStore, sessionTTL time.Duration) *AdminAuthController {
	return &AdminAuthController{
		AdminAuthService: adminAuthService,
		SessionStore:     sessionStore,
		SessionTTL:       sessionTTL,
	}
}

// AdminLogin godoc
// @Summary Admin login
// @Description Login with an admin account and create an admin session cookie.
// @Tags admin-auth
// @Accept json
// @Produce json
// @Param request body AdminLoginRequest true "Admin login request"
// @Success 200 {object} AdminUserResponse
// @Failure 400 {object} httpapi.ErrorResponse
// @Failure 401 {object} httpapi.ErrorResponse
// @Router /admin/auth/login [post]
func (c *AdminAuthController) Login(ctx *gin.Context) {
	var request AdminLoginRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		httpapi.WriteError(ctx, http.StatusBadRequest, err)
		return
	}

	adminUser, err := c.AdminAuthService.Login(ctx.Request.Context(), service.AdminLoginInput{
		Email:    request.Email,
		Password: request.Password,
	})
	if err != nil {
		httpapi.WriteError(ctx, http.StatusUnauthorized, err)
		return
	}

	token, err := c.SessionStore.Create(ctx.Request.Context(), session.SessionKindAdmin, adminUser.ID, c.SessionTTL)
	if err != nil {
		httpapi.WriteError(ctx, http.StatusInternalServerError, err)
		return
	}

	writeAdminSessionCookie(ctx, token, c.SessionTTL)
	ctx.JSON(http.StatusOK, newAdminUserResponse(adminUser))
}

// AdminLogout godoc
// @Summary Admin logout
// @Description Clear the current admin session cookie.
// @Tags admin-auth
// @Success 204
// @Failure 401 {object} httpapi.ErrorResponse
// @Router /admin/auth/logout [post]
func (c *AdminAuthController) Logout(ctx *gin.Context) {
	if token, err := ctx.Cookie(adminSessionCookieName); err == nil && token != "" {
		_ = c.SessionStore.Delete(ctx.Request.Context(), session.SessionKindAdmin, token)
	}
	clearAdminSessionCookie(ctx)
	ctx.Status(http.StatusNoContent)
}

// AdminMe godoc
// @Summary Get current admin
// @Description Get the currently authenticated admin user.
// @Tags admin-auth
// @Produce json
// @Success 200 {object} AdminUserResponse
// @Failure 401 {object} httpapi.ErrorResponse
// @Router /admin/me [get]
func (c *AdminAuthController) Me(ctx *gin.Context) {
	adminUser, _ := CurrentAdmin(ctx)
	ctx.JSON(http.StatusOK, newAdminUserResponse(adminUser))
}

func writeAdminSessionCookie(ctx *gin.Context, token string, ttl time.Duration) {
	maxAge := int(ttl.Seconds())
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(adminSessionCookieName, token, maxAge, "/", "", false, true)
}

func clearAdminSessionCookie(ctx *gin.Context) {
	ctx.SetSameSite(http.SameSiteLaxMode)
	ctx.SetCookie(adminSessionCookieName, "", -1, "/", "", false, true)
}
