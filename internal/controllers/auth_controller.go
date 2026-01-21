package controllers

import (
	"net/http"

	"start_golang_backend_beginner/internal/middleware"
	"start_golang_backend_beginner/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthController gère les endpoints d'authentification
type AuthController struct {
	authService *service.AuthService
}

// NewAuthController crée un nouveau controller d'authentification
func NewAuthController(authService *service.AuthService) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

// Login godoc
// @Summary      Login user
// @Description  Authenticate user and return JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body service.LoginRequest true "Login credentials"
// @Success      200 {object} service.LoginResponse
// @Failure      400 {object} map[string]interface{}
// @Failure      401 {object} map[string]interface{}
// @Router       /auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req service.LoginRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	// Récupérer l'IP du client
	ipAddress := ctx.ClientIP()

	response, err := c.authService.Login(&req, ipAddress)
	if err != nil {
		switch err {
		case service.ErrInvalidCredentials:
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid credentials",
				"code":  "INVALID_CREDENTIALS",
			})
		case service.ErrAccountLocked:
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": "account is locked",
				"code":  "ACCOUNT_LOCKED",
			})
		case service.ErrAccountInactive:
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": "account is inactive",
				"code":  "ACCOUNT_INACTIVE",
			})
		case service.ErrEmailNotVerified:
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": "email not verified",
				"code":  "EMAIL_NOT_VERIFIED",
			})
		case service.ErrNoTenantAccess:
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": "no tenant access",
				"code":  "NO_TENANT_ACCESS",
			})
		default:
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
				"code":  "INTERNAL_ERROR",
			})
		}
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// SelectTenant godoc
// @Summary      Select tenant
// @Description  Select a tenant and get JWT token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body map[string]string true "Tenant selection"
// @Success      200 {object} service.LoginResponse
// @Failure      400 {object} map[string]interface{}
// @Failure      403 {object} map[string]interface{}
// @Router       /auth/select-tenant [post]
func (c *AuthController) SelectTenant(ctx *gin.Context) {
	var req struct {
		UserID   string `json:"user_id" binding:"required"`
		TenantID string `json:"tenant_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	ipAddress := ctx.ClientIP()

	response, err := c.authService.SelectTenant(req.UserID, req.TenantID, ipAddress)
	if err != nil {
		if err == service.ErrInvalidTenant {
			ctx.JSON(http.StatusForbidden, gin.H{
				"error": "invalid tenant access",
				"code":  "INVALID_TENANT",
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// RefreshToken godoc
// @Summary      Refresh access token
// @Description  Get a new access token using refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body map[string]string true "Refresh token"
// @Success      200 {object} map[string]interface{}
// @Failure      401 {object} map[string]interface{}
// @Router       /auth/refresh [post]
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request",
		})
		return
	}

	tokens, err := c.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid or expired refresh token",
			"code":  "INVALID_REFRESH_TOKEN",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"tokens": tokens,
	})
}

// Logout godoc
// @Summary      Logout user
// @Description  Logout user and invalidate tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{}
// @Router       /auth/logout [post]
func (c *AuthController) Logout(ctx *gin.Context) {
	userID := middleware.GetUserID(ctx)
	tenantID := middleware.GetTenantID(ctx)
	sessionID := middleware.GetSessionID(ctx)
	ipAddress := ctx.ClientIP()

	err := c.authService.Logout(userID, tenantID, sessionID, ipAddress)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to logout",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "logged out successfully",
	})
}

// Register godoc
// @Summary      Register new user
// @Description  Register a new user account
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body map[string]string true "Registration data"
// @Success      201 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{}
// @Router       /auth/register [post]
func (c *AuthController) Register(ctx *gin.Context) {
	var req struct {
		Email     string `json:"email" binding:"required,email"`
		Password  string `json:"password" binding:"required,min=8"`
		FirstName string `json:"first_name" binding:"required"`
		LastName  string `json:"last_name" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	user, err := c.authService.RegisterUser(req.Email, req.Password, req.FirstName, req.LastName)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "failed to register user",
			"details": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "user registered successfully",
		"user": gin.H{
			"id":         user.ID,
			"email":      user.Email,
			"first_name": user.FirstName,
			"last_name":  user.LastName,
		},
	})
}

// ChangePassword godoc
// @Summary      Change password
// @Description  Change user password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body map[string]string true "Password change data"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} map[string]interface{}
// @Failure      401 {object} map[string]interface{}
// @Router       /auth/change-password [post]
func (c *AuthController) ChangePassword(ctx *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=8"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request",
			"details": err.Error(),
		})
		return
	}

	userID := middleware.GetUserID(ctx)

	err := c.authService.ChangePassword(userID, req.OldPassword, req.NewPassword)
	if err != nil {
		if err == service.ErrInvalidCredentials {
			ctx.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid old password",
				"code":  "INVALID_OLD_PASSWORD",
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to change password",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "password changed successfully",
	})
}

// Me godoc
// @Summary      Get current user info
// @Description  Get authenticated user information
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{}
// @Router       /auth/me [get]
func (c *AuthController) Me(ctx *gin.Context) {
	claims := middleware.GetClaims(ctx)
	if claims == nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"user": gin.H{
			"id":           claims.UserID,
			"email":        claims.Email,
			"full_name":    claims.FullName,
			"tenant_id":    claims.TenantID,
			"tenant_name":  claims.TenantName,
			"role_id":      claims.RoleID,
			"role_name":    claims.RoleName,
			"role_level":   claims.RoleLevel,
			"permissions":  claims.Permissions,
			"scope_type":   claims.ScopeType,
			"scope_id":     claims.ScopeID,
			"mfa_verified": claims.MFAVerified,
		},
	})
}
