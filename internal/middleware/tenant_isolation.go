package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// TenantIsolationMiddleware assure l'isolation stricte des données par tenant
type TenantIsolationMiddleware struct {
	db *gorm.DB
}

// NewTenantIsolationMiddleware crée un nouveau middleware d'isolation
func NewTenantIsolationMiddleware(db *gorm.DB) *TenantIsolationMiddleware {
	return &TenantIsolationMiddleware{
		db: db,
	}
}

// Isolate middleware qui injecte automatiquement le tenant_id dans toutes les requêtes
func (m *TenantIsolationMiddleware) Isolate() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "unauthorized - no tenant context",
				"code":  "NO_TENANT_CONTEXT",
			})
			c.Abort()
			return
		}

		// Créer une nouvelle session DB avec le filtre tenant_id
		tenantDB := m.db.Session(&gorm.Session{})

		// Ajouter un callback global pour filtrer par tenant_id
		tenantDB.Callback().Query().Before("gorm:query").Register("tenant_isolation:query", func(db *gorm.DB) {
			// Vérifier si la table a un champ tenant_id
			if db.Statement.Schema != nil {
				if field := db.Statement.Schema.LookUpField("TenantID"); field != nil {
					// Ajouter le filtre tenant_id si pas déjà présent
					if !hasTenantFilter(db) {
						db.Where("tenant_id = ?", claims.TenantID)
					}
				}
			}
		})

		// Ajouter un callback pour les créations
		tenantDB.Callback().Create().Before("gorm:create").Register("tenant_isolation:create", func(db *gorm.DB) {
			if db.Statement.Schema != nil {
				if field := db.Statement.Schema.LookUpField("TenantID"); field != nil {
					// Injecter automatiquement le tenant_id
					_ = field.Set(db.Statement.Context, db.Statement.ReflectValue, claims.TenantID)
				}
			}
		})

		// Stocker la DB tenant-scopée dans le contexte
		c.Set("tenant_db", tenantDB)

		c.Next()
	}
}

// GetTenantDB récupère la DB avec isolation tenant du contexte
func GetTenantDB(c *gin.Context) *gorm.DB {
	value, exists := c.Get("tenant_db")
	if !exists {
		return nil
	}

	db, ok := value.(*gorm.DB)
	if !ok {
		return nil
	}

	return db
}

// ValidateTenantAccess middleware qui valide l'accès à une ressource tenant-specific
func (m *TenantIsolationMiddleware) ValidateTenantAccess(resourceTenantID string) gin.HandlerFunc {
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

		// Vérifier que le tenant de la ressource correspond au tenant du token
		if claims.TenantID != resourceTenantID {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "access denied - tenant mismatch",
				"code":  "TENANT_MISMATCH",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// hasTenantFilter vérifie si un filtre tenant_id est déjà présent
func hasTenantFilter(db *gorm.DB) bool {
	if db.Statement.Clauses == nil {
		return false
	}

	// Vérifier dans les clauses WHERE
	if whereClause, ok := db.Statement.Clauses["WHERE"]; ok {
		// Conversion type assertion
		if clause, ok := whereClause.Expression.(interface{ String() string }); ok {
			clauseStr := clause.String()
			// Vérifier si tenant_id est déjà dans la clause
			return contains(clauseStr, "tenant_id")
		}
	}

	return false
}

// contains vérifie si une string contient une substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > len(substr) && (s[:len(substr)] == substr ||
		s[len(s)-len(substr):] == substr ||
		containsMiddle(s, substr)))
}

func containsMiddle(s, substr string) bool {
	for i := 0; i < len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// TenantSwitchGuard empêche le changement de tenant sans ré-authentification
type TenantSwitchGuard struct{}

// NewTenantSwitchGuard crée un nouveau guard
func NewTenantSwitchGuard() *TenantSwitchGuard {
	return &TenantSwitchGuard{}
}

// Guard middleware qui détecte les tentatives de changement de tenant
func (g *TenantSwitchGuard) Guard() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims := GetClaims(c)
		if claims == nil {
			c.Next()
			return
		}

		// Vérifier si un tenant_id est fourni dans le body/params
		requestedTenant := c.Param("tenant_id")
		if requestedTenant == "" {
			requestedTenant = c.Query("tenant_id")
		}

		// Si un tenant est demandé et ne correspond pas au token
		if requestedTenant != "" && requestedTenant != claims.TenantID {
			c.JSON(http.StatusForbidden, gin.H{
				"error":   "tenant switch requires re-authentication",
				"code":    "TENANT_SWITCH_DENIED",
				"message": "You must re-authenticate to switch tenants",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
