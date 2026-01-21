package middleware

import (
	"net/http"
	"strings"

	"start_golang_backend_beginner/pkg/utils"

	"github.com/gin-gonic/gin"
)

// ContextKey type pour les clés de contexte
type ContextKey string

const (
	UserClaimsKey ContextKey = "user_claims"
	TenantIDKey   ContextKey = "tenant_id"
	UserIDKey     ContextKey = "user_id"
	SessionIDKey  ContextKey = "session_id"
)

// AuthMiddleware est le middleware d'authentification JWT
type AuthMiddleware struct {
	jwtManager *utils.JWTManager
}

// NewAuthMiddleware crée un nouveau middleware d'authentification
func NewAuthMiddleware(jwtManager *utils.JWTManager) *AuthMiddleware {
	return &AuthMiddleware{
		jwtManager: jwtManager,
	}
}

// Authenticate middleware qui vérifie le JWT
func (m *AuthMiddleware) Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Extraire le token du header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "missing authorization header",
				"code":  "MISSING_TOKEN",
			})
			c.Abort()
			return
		}

		// Vérifier le format "Bearer {token}"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header format",
				"code":  "INVALID_TOKEN_FORMAT",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Valider le token
		claims, err := m.jwtManager.ValidateToken(tokenString)
		if err != nil {
			switch err {
			case utils.ErrExpiredToken:
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "token has expired",
					"code":  "TOKEN_EXPIRED",
				})
			case utils.ErrMissingClaims:
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "invalid token claims",
					"code":  "INVALID_CLAIMS",
				})
			default:
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "invalid token",
					"code":  "INVALID_TOKEN",
				})
			}
			c.Abort()
			return
		}

		// Stocker les claims dans le contexte
		c.Set(string(UserClaimsKey), claims)
		c.Set(string(TenantIDKey), claims.TenantID)
		c.Set(string(UserIDKey), claims.UserID)
		c.Set(string(SessionIDKey), claims.SessionID)

		c.Next()
	}
}

// RequireTenant middleware qui vérifie que le tenant du token correspond
func (m *AuthMiddleware) RequireTenant(tenantID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"code":  "UNAUTHORIZED",
			})
			c.Abort()
			return
		}

		if !claims.IsForTenant(tenantID) {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "access denied for this tenant",
				"code":  "TENANT_MISMATCH",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequirePermission middleware qui vérifie une permission spécifique
func (m *AuthMiddleware) RequirePermission(permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"code":  "UNAUTHORIZED",
			})
			c.Abort()
			return
		}

		if !claims.HasPermission(permission) {
			c.JSON(http.StatusForbidden, gin.H{
				"error":    "insufficient permissions",
				"code":     "INSUFFICIENT_PERMISSIONS",
				"required": permission,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAnyPermission middleware qui vérifie au moins une permission
func (m *AuthMiddleware) RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"code":  "UNAUTHORIZED",
			})
			c.Abort()
			return
		}

		if !claims.HasAnyPermission(permissions...) {
			c.JSON(http.StatusForbidden, gin.H{
				"error":        "insufficient permissions",
				"code":         "INSUFFICIENT_PERMISSIONS",
				"required_any": permissions,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireAllPermissions middleware qui vérifie toutes les permissions
func (m *AuthMiddleware) RequireAllPermissions(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"code":  "UNAUTHORIZED",
			})
			c.Abort()
			return
		}

		if !claims.HasAllPermissions(permissions...) {
			c.JSON(http.StatusForbidden, gin.H{
				"error":        "insufficient permissions",
				"code":         "INSUFFICIENT_PERMISSIONS",
				"required_all": permissions,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireMFA middleware qui vérifie que MFA a été validé
func (m *AuthMiddleware) RequireMFA() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"code":  "UNAUTHORIZED",
			})
			c.Abort()
			return
		}

		if !claims.MFAVerified {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "MFA verification required",
				"code":  "MFA_REQUIRED",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRoleLevel middleware qui vérifie le niveau minimum du rôle
func (m *AuthMiddleware) RequireRoleLevel(minLevel int) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized",
				"code":  "UNAUTHORIZED",
			})
			c.Abort()
			return
		}

		if claims.RoleLevel < minLevel {
			c.JSON(http.StatusForbidden, gin.H{
				"error":          "insufficient role level",
				"code":           "INSUFFICIENT_ROLE_LEVEL",
				"required_level": minLevel,
				"current_level":  claims.RoleLevel,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// GetClaims récupère les claims JWT du contexte
func GetClaims(c *gin.Context) *utils.JWTClaims {
	value, exists := c.Get(string(UserClaimsKey))
	if !exists {
		return nil
	}

	claims, ok := value.(*utils.JWTClaims)
	if !ok {
		return nil
	}

	return claims
}

// GetTenantID récupère l'ID du tenant du contexte
func GetTenantID(c *gin.Context) string {
	value, exists := c.Get(string(TenantIDKey))
	if !exists {
		return ""
	}

	tenantID, ok := value.(string)
	if !ok {
		return ""
	}

	return tenantID
}

// GetUserID récupère l'ID de l'utilisateur du contexte
func GetUserID(c *gin.Context) string {
	value, exists := c.Get(string(UserIDKey))
	if !exists {
		return ""
	}

	userID, ok := value.(string)
	if !ok {
		return ""
	}

	return userID
}

// GetSessionID récupère l'ID de session du contexte
func GetSessionID(c *gin.Context) string {
	value, exists := c.Get(string(SessionIDKey))
	if !exists {
		return ""
	}

	sessionID, ok := value.(string)
	if !ok {
		return ""
	}

	return sessionID
}
