package controllers

import (
	"net/http"

	"start_golang_backend_beginner/internal/middleware"
	"start_golang_backend_beginner/internal/models"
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
// @Description  Authenticate user and return JWT token (or list of available tenants for multi-tenant users)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body models.LoginDTO true "Login credentials"
// @Success      200 {object} service.LoginResponse "Successful login with tokens and user info, or tenant selection required"
// @Failure      400 {object} models.ErrorResponseDTO "Invalid request"
// @Failure      401 {object} models.ErrorResponseDTO "Invalid credentials"
// @Failure      403 {object} models.ErrorResponseDTO "Account locked, inactive, or email not verified"
// @Failure      500 {object} models.ErrorResponseDTO "Internal server error"
// @Router       /auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req service.LoginRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	// Récupérer l'IP du client
	ipAddress := ctx.ClientIP()

	response, err := c.authService.Login(&req, ipAddress)
	if err != nil {
		switch err {
		case service.ErrInvalidCredentials:
			ctx.JSON(http.StatusUnauthorized, models.ErrorResponseDTO{
				Error:   "invalid credentials",
				Code:    "INVALID_CREDENTIALS",
				Message: "Email or password is incorrect",
			})
		case service.ErrAccountLocked:
			ctx.JSON(http.StatusForbidden, models.ErrorResponseDTO{
				Error:   "account is locked",
				Code:    "ACCOUNT_LOCKED",
				Message: "Your account has been locked due to multiple failed login attempts. Please try again in 30 minutes.",
			})
		case service.ErrAccountInactive:
			ctx.JSON(http.StatusForbidden, models.ErrorResponseDTO{
				Error:   "account is inactive",
				Code:    "ACCOUNT_INACTIVE",
				Message: "Your account is inactive. Please contact support.",
			})
		case service.ErrEmailNotVerified:
			ctx.JSON(http.StatusForbidden, models.ErrorResponseDTO{
				Error:   "email not verified",
				Code:    "EMAIL_NOT_VERIFIED",
				Message: "Please verify your email address before logging in.",
			})
		case service.ErrNoTenantAccess:
			ctx.JSON(http.StatusForbidden, models.ErrorResponseDTO{
				Error:   "no tenant access",
				Code:    "NO_TENANT_ACCESS",
				Message: "You don't have access to any tenant. Please contact support.",
			})
		default:
			ctx.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
				Error: "internal server error",
				Code:  "INTERNAL_ERROR",
			})
		}
		return
	}

	ctx.JSON(http.StatusOK, response)
}

// SelectTenant godoc
// @Summary      Select tenant
// @Description  Select a tenant and get JWT token (for multi-tenant users)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body models.SelectTenantDTO true "Tenant selection with email and tenant_id"
// @Success      200 {object} service.LoginResponse "Successful tenant selection with tokens and user info"
// @Failure      400 {object} models.ErrorResponseDTO "Invalid request"
// @Failure      401 {object} models.ErrorResponseDTO "Invalid credentials"
// @Failure      403 {object} models.ErrorResponseDTO "Invalid tenant access, account inactive, or email not verified"
// @Failure      500 {object} models.ErrorResponseDTO "Internal server error"
// @Router       /auth/select-tenant [post]
func (c *AuthController) SelectTenant(ctx *gin.Context) {
	var req models.SelectTenantDTO

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	ipAddress := ctx.ClientIP()

	response, err := c.authService.SelectTenant(req.Email, req.TenantID, ipAddress)
	if err != nil {
		switch err {
		case service.ErrInvalidTenant:
			ctx.JSON(http.StatusForbidden, models.ErrorResponseDTO{
				Error:   "invalid tenant access",
				Code:    "INVALID_TENANT",
				Message: "You don't have access to this tenant",
			})
		case service.ErrInvalidCredentials:
			ctx.JSON(http.StatusUnauthorized, models.ErrorResponseDTO{
				Error:   "invalid credentials",
				Code:    "INVALID_CREDENTIALS",
				Message: "User not found",
			})
		case service.ErrEmailNotVerified:
			ctx.JSON(http.StatusForbidden, models.ErrorResponseDTO{
				Error:   "email not verified",
				Code:    "EMAIL_NOT_VERIFIED",
				Message: "Please verify your email before selecting a tenant",
			})
		case service.ErrAccountInactive:
			ctx.JSON(http.StatusForbidden, models.ErrorResponseDTO{
				Error:   "account inactive",
				Code:    "ACCOUNT_INACTIVE",
				Message: "Your account is inactive",
			})
		default:
			ctx.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
				Error: "internal server error",
				Code:  "INTERNAL_ERROR",
			})
		}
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
// @Param        request body models.RefreshTokenDTO true "Refresh token"
// @Success      200 {object} map[string]interface{} "New token pair"
// @Failure      400 {object} models.ErrorResponseDTO "Invalid request"
// @Failure      401 {object} models.ErrorResponseDTO "Invalid or expired refresh token"
// @Failure      500 {object} models.ErrorResponseDTO "Internal server error"
// @Router       /auth/refresh [post]
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req models.RefreshTokenDTO

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error: "invalid request",
			Code:  "INVALID_REQUEST",
		})
		return
	}

	tokens, err := c.authService.RefreshToken(req.RefreshToken)
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, models.ErrorResponseDTO{
			Error:   "invalid or expired refresh token",
			Code:    "INVALID_REFRESH_TOKEN",
			Message: "Your session has expired. Please login again.",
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
// @Success      200 {object} models.SuccessResponseDTO "Successfully logged out"
// @Failure      401 {object} models.ErrorResponseDTO "Unauthorized"
// @Failure      500 {object} models.ErrorResponseDTO "Internal server error"
// @Router       /auth/logout [post]
func (c *AuthController) Logout(ctx *gin.Context) {
	userID := middleware.GetUserID(ctx)
	tenantID := middleware.GetTenantID(ctx)
	sessionID := middleware.GetSessionID(ctx)
	ipAddress := ctx.ClientIP()

	err := c.authService.Logout(userID, tenantID, sessionID, ipAddress)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to logout",
			Code:  "LOGOUT_FAILED",
		})
		return
	}

	ctx.JSON(http.StatusOK, models.SuccessResponseDTO{
		Success: true,
		Message: "logged out successfully",
	})
}

// Register godoc
// @Summary      Register new user
// @Description  Register a new user account
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        request body models.RegisterDTO true "Registration data"
// @Success      201 {object} models.SuccessResponseDTO "User registered successfully"
// @Failure      400 {object} models.ErrorResponseDTO "Invalid request or email already exists"
// @Failure      500 {object} models.ErrorResponseDTO "Internal server error"
// @Router       /auth/register [post]
func (c *AuthController) Register(ctx *gin.Context) {
	var req models.RegisterDTO

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	user, err := c.authService.RegisterUser(req.Email, req.Password, req.FirstName, req.LastName)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "failed to register user",
			Code:    "REGISTRATION_FAILED",
			Details: map[string]interface{}{"error": err.Error()},
		})
		return
	}

	ctx.JSON(http.StatusCreated, models.SuccessResponseDTO{
		Success: true,
		Message: "user registered successfully",
		Data: gin.H{
			"id":         user.ID,
			"email":      user.Email,
			"first_name": user.FirstName,
			"last_name":  user.LastName,
		},
	})
}

// ChangePassword godoc
// @Summary      Change password
// @Description  Change user password (requires authentication)
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        request body models.ChangePasswordDTO true "Password change data"
// @Success      200 {object} models.SuccessResponseDTO "Password changed successfully"
// @Failure      400 {object} models.ErrorResponseDTO "Invalid request"
// @Failure      401 {object} models.ErrorResponseDTO "Unauthorized or invalid old password"
// @Failure      500 {object} models.ErrorResponseDTO "Internal server error"
// @Router       /auth/change-password [post]
func (c *AuthController) ChangePassword(ctx *gin.Context) {
	var req models.ChangePasswordDTO

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, models.ErrorResponseDTO{
			Error:   "invalid request",
			Code:    "INVALID_REQUEST",
			Details: map[string]interface{}{"validation": err.Error()},
		})
		return
	}

	userID := middleware.GetUserID(ctx)

	err := c.authService.ChangePassword(userID, req.OldPassword, req.NewPassword)
	if err != nil {
		if err == service.ErrInvalidCredentials {
			ctx.JSON(http.StatusUnauthorized, models.ErrorResponseDTO{
				Error:   "invalid old password",
				Code:    "INVALID_OLD_PASSWORD",
				Message: "The old password you entered is incorrect",
			})
			return
		}

		ctx.JSON(http.StatusInternalServerError, models.ErrorResponseDTO{
			Error: "failed to change password",
			Code:  "PASSWORD_CHANGE_FAILED",
		})
		return
	}

	ctx.JSON(http.StatusOK, models.SuccessResponseDTO{
		Success: true,
		Message: "password changed successfully",
	})
}

// Me godoc
// @Summary      Get current user info
// @Description  Get authenticated user information with tenant and role details
// @Tags         auth
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Success      200 {object} map[string]interface{} "Current user information from JWT claims"
// @Failure      401 {object} models.ErrorResponseDTO "Unauthorized"
// @Router       /auth/me [get]
func (c *AuthController) Me(ctx *gin.Context) {
	claims := middleware.GetClaims(ctx)
	if claims == nil {
		ctx.JSON(http.StatusUnauthorized, models.ErrorResponseDTO{
			Error: "unauthorized",
			Code:  "UNAUTHORIZED",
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
