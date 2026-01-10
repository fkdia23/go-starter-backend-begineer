package middleware

import (
	"net/http"
	"start_golang_backend_beginner/internal/views"
	"start_golang_backend_beginner/pkg/utils"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware vérifie l'authentification JWT
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Récupérer le token depuis le header Authorization
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			views.ErrorResponse(c, http.StatusUnauthorized, "Token d'authentification manquant", nil)
			c.Abort()
			return
		}

		// Extraire le token (format: "Bearer <token>")
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			views.ErrorResponse(c, http.StatusUnauthorized, "Format de token invalide", nil)
			c.Abort()
			return
		}

		tokenString := parts[1]

		// Valider le token
		claims, err := utils.ValidateJWT(tokenString)
		if err != nil {
			views.ErrorResponse(c, http.StatusUnauthorized, "Token invalide ou expiré", err)
			c.Abort()
			return
		}

		// Stocker les informations de l'utilisateur dans le contexte
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)

		c.Next()
	}
}