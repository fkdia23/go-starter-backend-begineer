package routes

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"start_golang_backend_beginner/internal/controllers"
	"start_golang_backend_beginner/internal/middleware"
	"start_golang_backend_beginner/internal/models"
)

// SetupRoutes configure toutes les routes de l'application
func SetupRoutes(
	router *gin.Engine,
	authController *controllers.AuthController,
	userController *controllers.UserController,
	roleController *controllers.RoleController,
	permissionController *controllers.PermissionController,
	tenantController *controllers.TenantController,
	authMiddleware *middleware.AuthMiddleware,
	tenantIsolationMiddleware *middleware.TenantIsolationMiddleware,
) {
	// ============================================
	// DOCUMENTATION SWAGGER
	// ============================================
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ============================================
	// HEALTH CHECK
	// ============================================
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "hospital-platform-api",
			"version": "1.0.0",
		})
	})

	// ============================================
	// API v1
	// ============================================
	v1 := router.Group("/api/v1")
	{
		// ============================================
		// AUTH - Routes publiques
		// ============================================
		auth := v1.Group("/auth")
		{
			// Publiques
			auth.POST("/login", authController.Login)
			auth.POST("/register", authController.Register)
			auth.POST("/select-tenant", authController.SelectTenant)
			auth.POST("/refresh", authController.RefreshToken)

			// Protégées (JWT requis)
			authenticated := auth.Group("")
			authenticated.Use(authMiddleware.Authenticate())
			{
				authenticated.POST("/logout", authController.Logout)
				authenticated.POST("/change-password", authController.ChangePassword)
				authenticated.GET("/me", authController.Me)
			}
		}

		// ============================================
		// TENANTS - Routes utilisateur
		// ============================================
		tenants := v1.Group("/tenants")
		tenants.Use(authMiddleware.Authenticate())
		{
			// Mes tenants accessibles
			tenants.GET("/my-tenants", tenantController.GetMyTenants)
		}

		// ============================================
		// ROUTES PROTÉGÉES (Auth + Tenant Isolation)
		// ============================================
		protected := v1.Group("")
		protected.Use(authMiddleware.Authenticate())
		protected.Use(tenantIsolationMiddleware.Isolate())
		{
			// ========================================
			// USERS - Gestion utilisateurs de base
			// ========================================
			users := protected.Group("/users")
			{
				users.GET("", userController.GetAll)
				users.GET("/:id", userController.GetByID)
				users.POST("", userController.Create)
				users.PUT("/:id", userController.Update)
				users.DELETE("/:id", userController.Delete)
				users.POST("/:id/assign-role", userController.AssignRole)
				users.POST("/:id/revoke-role", userController.RevokeRole)
			}

			// ========================================
			// PATIENTS (exemple avec permissions)
			// ========================================
			patients := protected.Group("/patients")
			{
				patients.GET("",
					authMiddleware.RequireAnyPermission(
						"read:patient:self",
						"read:patient:service",
						"read:patient:hospital",
					),
					placeholderHandler("List patients"),
				)

				patients.GET("/:id",
					authMiddleware.RequireAnyPermission(
						"read:patient:self",
						"read:patient:service",
						"read:patient:hospital",
					),
					placeholderHandler("Get patient"),
				)

				patients.POST("",
					authMiddleware.RequirePermission("create:patient:service"),
					placeholderHandler("Create patient"),
				)

				patients.PUT("/:id",
					authMiddleware.RequireAnyPermission(
						"write:patient:service",
						"write:patient:hospital",
					),
					placeholderHandler("Update patient"),
				)

				patients.DELETE("/:id",
					authMiddleware.RequirePermission("delete:patient:hospital"),
					placeholderHandler("Delete patient"),
				)
			}

			// ========================================
			// DOSSIERS MÉDICAUX
			// ========================================
			dossiers := protected.Group("/dossiers")
			{
				dossiers.GET("",
					authMiddleware.RequireAnyPermission(
						"read:dossier:service",
						"read:dossier:hospital",
					),
					placeholderHandler("List dossiers"),
				)

				dossiers.GET("/:id",
					authMiddleware.RequireAnyPermission(
						"read:dossier:self",
						"read:dossier:service",
						"read:dossier:hospital",
					),
					placeholderHandler("Get dossier"),
				)

				dossiers.POST("",
					authMiddleware.RequirePermission("write:dossier:service"),
					placeholderHandler("Create dossier"),
				)

				dossiers.PUT("/:id",
					authMiddleware.RequireAnyPermission(
						"write:dossier:service",
						"write:dossier:hospital",
					),
					placeholderHandler("Update dossier"),
				)
			}

			// ========================================
			// PRESCRIPTIONS
			// ========================================
			prescriptions := protected.Group("/prescriptions")
			{
				prescriptions.GET("",
					authMiddleware.RequireAnyPermission(
						"read:prescription:self",
						"read:prescription:service",
					),
					placeholderHandler("List prescriptions"),
				)

				prescriptions.POST("",
					authMiddleware.RequirePermission("create:prescription:service"),
					authMiddleware.RequireRoleLevel(int(models.RoleLevelMedecin)),
					placeholderHandler("Create prescription"),
				)

				prescriptions.PUT("/:id",
					authMiddleware.RequirePermission("write:prescription:service"),
					placeholderHandler("Update prescription"),
				)

				prescriptions.DELETE("/:id",
					authMiddleware.RequirePermission("delete:prescription:service"),
					placeholderHandler("Cancel prescription"),
				)
			}

			// ========================================
			// ADMINISTRATION
			// ========================================
			admin := protected.Group("/admin")
			{
				// ================================
				// ROLES
				// ================================
				roles := admin.Group("/roles")
				{
					// Liste et détails (accessibles aux gestionnaires)
					roles.GET("",
						authMiddleware.RequireAnyPermission(
							"manage:roles:hospital",
							"manage:roles:system",
						),
						roleController.GetAll,
					)

					roles.GET("/:id",
						authMiddleware.RequireAnyPermission(
							"manage:roles:hospital",
							"manage:roles:system",
						),
						roleController.GetByID,
					)

					// CRUD (Admin seulement)
					roles.POST("",
						authMiddleware.RequirePermission("manage:roles:system"),
						authMiddleware.RequireRoleLevel(int(models.RoleLevelAdmin)),
						roleController.Create,
					)

					roles.PUT("/:id",
						authMiddleware.RequirePermission("manage:roles:system"),
						authMiddleware.RequireRoleLevel(int(models.RoleLevelAdmin)),
						roleController.Update,
					)

					roles.DELETE("/:id",
						authMiddleware.RequirePermission("manage:roles:system"),
						authMiddleware.RequireRoleLevel(int(models.RoleLevelAdmin)),
						roleController.Delete,
					)

					// Gestion des permissions
					roles.POST("/:id/permissions",
						authMiddleware.RequirePermission("manage:roles:system"),
						authMiddleware.RequireRoleLevel(int(models.RoleLevelAdmin)),
						roleController.AssignPermissions,
					)
				}

				// ================================
				// PERMISSIONS
				// ================================
				permissions := admin.Group("/permissions")
				{
					// Liste et détails
					permissions.GET("",
						authMiddleware.RequireAnyPermission(
							"manage:roles:hospital",
							"manage:roles:system",
						),
						permissionController.GetAll,
					)

					permissions.GET("/:id",
						authMiddleware.RequireAnyPermission(
							"manage:roles:hospital",
							"manage:roles:system",
						),
						permissionController.GetByID,
					)

					// Helpers pour les dropdowns frontend
					permissions.GET("/resources",
						authMiddleware.RequireAnyPermission(
							"manage:roles:hospital",
							"manage:roles:system",
						),
						permissionController.GetResources,
					)

					permissions.GET("/actions",
						authMiddleware.RequireAnyPermission(
							"manage:roles:hospital",
							"manage:roles:system",
						),
						permissionController.GetActions,
					)

					permissions.GET("/scopes",
						authMiddleware.RequireAnyPermission(
							"manage:roles:hospital",
							"manage:roles:system",
						),
						permissionController.GetScopes,
					)

					// Création (Admin seulement)
					permissions.POST("",
						authMiddleware.RequirePermission("manage:roles:system"),
						authMiddleware.RequireRoleLevel(int(models.RoleLevelAdmin)),
						permissionController.Create,
					)
				}

				// ================================
				// TENANTS (Admin routes)
				// ================================
				tenants := admin.Group("/tenants")
				tenants.Use(authMiddleware.RequireRoleLevel(int(models.RoleLevelSuperDirecteur)))
				{
					tenants.GET("", tenantController.GetAll)
					tenants.GET("/:id", tenantController.GetByID)

					// Création (Admin seulement)
					tenants.POST("",
						authMiddleware.RequireRoleLevel(int(models.RoleLevelAdmin)),
						tenantController.Create,
					)

					tenants.PUT("/:id", tenantController.Update)

					tenants.DELETE("/:id",
						authMiddleware.RequireRoleLevel(int(models.RoleLevelAdmin)),
						tenantController.Delete,
					)
				}

				// ================================
				// AUDIT LOGS
				// ================================
				audit := admin.Group("/audit")
				audit.Use(authMiddleware.RequireRoleLevel(int(models.RoleLevelChefService)))
				{
					audit.GET("/logs", placeholderHandler("Get audit logs"))

					audit.GET("/emergency-access",
						authMiddleware.RequireRoleLevel(int(models.RoleLevelDirecteur)),
						placeholderHandler("Get emergency access logs"),
					)
				}
			}

			// ========================================
			// EMERGENCY (Break-glass)
			// ========================================
			emergency := protected.Group("/emergency")
			emergency.Use(authMiddleware.RequirePermission("emergency:access:hospital"))
			emergency.Use(authMiddleware.RequireMFA())
			{
				emergency.POST("/access", placeholderHandler("Request emergency access"))
			}
		}
	}
}

// placeholderHandler crée un handler temporaire pour les endpoints non implémentés
func placeholderHandler(description string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusNotImplemented, models.ErrorResponseDTO{
			Error:   "endpoint not implemented yet",
			Code:    "NOT_IMPLEMENTED",
			Details: map[string]interface{}{"description": description},
		})
	}
}

// SetupMiddlewares configure les middlewares globaux
func SetupMiddlewares(router *gin.Engine) {
	// Recovery middleware
	router.Use(gin.Recovery())

	// Logger middleware
	router.Use(gin.Logger())

	// CORS
	SetupCORS(router)

	// Request ID
	router.Use(func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = generateRequestID()
		}
		c.Set("request_id", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)
		c.Next()
	})
}

// SetupCORS configure les CORS
func SetupCORS(router *gin.Engine) {
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE, PATCH")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})
}

// generateRequestID génère un ID unique pour chaque requête
func generateRequestID() string {
	// Utiliser uuid ou autre générateur
	return "req_" + time.Now().Format("20060102150405")
}
