package routes

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"start_golang_backend_beginner/internal/controllers"
	"start_golang_backend_beginner/internal/middleware"
)

// SetupRoutes configure toutes les routes de l'application
func SetupRoutes(
	router *gin.Engine,
	authController *controllers.AuthController,
	userController *controllers.UserController,
	authMiddleware *middleware.AuthMiddleware,
	tenantIsolationMiddleware *middleware.TenantIsolationMiddleware,
) {
	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "hospital-platform-api",
		})
	})

	// API v1
	v1 := router.Group("/api/v1")
	{
		// ============================================
		// Routes publiques (Auth)
		// ============================================
		auth := v1.Group("/auth")
		{
			auth.POST("/login", authController.Login)
			auth.POST("/register", authController.Register)
			auth.POST("/select-tenant", authController.SelectTenant)
			auth.POST("/refresh", authController.RefreshToken)

			// Routes protégées d'auth
			authenticated := auth.Group("")
			authenticated.Use(authMiddleware.Authenticate())
			{
				authenticated.POST("/logout", authController.Logout)
				authenticated.POST("/change-password", authController.ChangePassword)
				authenticated.GET("/me", authController.Me)
			}
		}

		// ============================================
		// Routes protégées (Require Auth + Tenant Isolation)
		// ============================================
		protected := v1.Group("")
		protected.Use(authMiddleware.Authenticate())
		protected.Use(tenantIsolationMiddleware.Isolate())
		{
			// ========== PATIENTS ==========
			patients := protected.Group("/patients")
			{
				// Lire les patients (selon le scope)
				patients.GET("",
					authMiddleware.RequireAnyPermission(
						"read:patient:self",
						"read:patient:service",
						"read:patient:hospital",
					),
					// TODO: PatientController.List
				)

				patients.GET("/:id",
					authMiddleware.RequireAnyPermission(
						"read:patient:self",
						"read:patient:service",
						"read:patient:hospital",
					),
					// TODO: PatientController.Get
				)

				// Créer un patient
				patients.POST("",
					authMiddleware.RequirePermission("create:patient:service"),
					// TODO: PatientController.Create
				)

				// Modifier un patient
				patients.PUT("/:id",
					authMiddleware.RequireAnyPermission(
						"write:patient:service",
						"write:patient:hospital",
					),
					// TODO: PatientController.Update
				)

				// Supprimer un patient
				patients.DELETE("/:id",
					authMiddleware.RequirePermission("delete:patient:hospital"),
					// TODO: PatientController.Delete
				)
			}

			// ========== DOSSIERS MÉDICAUX ==========
			dossiers := protected.Group("/dossiers")
			{
				dossiers.GET("",
					authMiddleware.RequireAnyPermission(
						"read:dossier:service",
						"read:dossier:hospital",
					),
					// TODO: DossierController.List
				)

				dossiers.GET("/:id",
					authMiddleware.RequireAnyPermission(
						"read:dossier:self",
						"read:dossier:service",
						"read:dossier:hospital",
					),
					// TODO: DossierController.Get
				)

				dossiers.POST("",
					authMiddleware.RequirePermission("write:dossier:service"),
					// TODO: DossierController.Create
				)

				dossiers.PUT("/:id",
					authMiddleware.RequireAnyPermission(
						"write:dossier:service",
						"write:dossier:hospital",
					),
					// TODO: DossierController.Update
				)
			}

			// ========== PRESCRIPTIONS ==========
			prescriptions := protected.Group("/prescriptions")
			{
				prescriptions.GET("",
					authMiddleware.RequireAnyPermission(
						"read:prescription:self",
						"read:prescription:service",
					),
					// TODO: PrescriptionController.List
				)

				prescriptions.POST("",
					authMiddleware.RequirePermission("create:prescription:service"),
					authMiddleware.RequireRoleLevel(4), // Niveau Médecin minimum
					// TODO: PrescriptionController.Create
				)

				prescriptions.PUT("/:id",
					authMiddleware.RequirePermission("write:prescription:service"),
					// TODO: PrescriptionController.Update
				)

				prescriptions.DELETE("/:id",
					authMiddleware.RequirePermission("delete:prescription:service"),
					// TODO: PrescriptionController.Cancel
				)
			}

			// ========== ADMINISTRATION ==========
			admin := protected.Group("/admin")
			{
				// ========== USERS ==========
				users := admin.Group("/users")
				{
					users.GET("",
						authMiddleware.RequireAnyPermission(
							"manage:users:service",
							"manage:users:hospital",
							"manage:users:system",
						),
						// TODO: UserController.List
					)

					users.POST("",
						authMiddleware.RequireAnyPermission(
							"manage:users:hospital",
							"manage:users:system",
						),
						// TODO: UserController.Create
					)

					users.PUT("/:id",
						authMiddleware.RequireAnyPermission(
							"manage:users:hospital",
							"manage:users:system",
						),
						// TODO: UserController.Update
					)

					// Assigner un rôle
					users.POST("/:id/assign-role",
						authMiddleware.RequireAnyPermission(
							"manage:users:hospital",
							"manage:users:system",
						),
						// TODO: UserController.AssignRole
					)
				}

				// ========== ROLES ==========
				roles := admin.Group("/roles")
				{
					roles.GET("",
						authMiddleware.RequireAnyPermission(
							"manage:roles:hospital",
							"manage:roles:system",
						),
						// TODO: RoleController.List
					)

					roles.POST("",
						authMiddleware.RequirePermission("manage:roles:system"),
						authMiddleware.RequireRoleLevel(8), // Admin seulement
						// TODO: RoleController.Create
					)

					// Assigner des permissions à un rôle
					roles.POST("/:id/permissions",
						authMiddleware.RequirePermission("manage:roles:system"),
						// TODO: RoleController.AssignPermissions
					)
				}

				// ========== TENANTS ==========
				tenants := admin.Group("/tenants")
				tenants.Use(authMiddleware.RequireRoleLevel(7)) // Super Directeur minimum
				{
					tenants.GET("") // TODO: TenantController.List

					tenants.POST("",
						authMiddleware.RequireRoleLevel(8), // Admin seulement
						// TODO: TenantController.Create
					)

					tenants.PUT("/:id") // TODO: TenantController.Update

				}

				// ========== AUDIT LOGS ==========
				audit := admin.Group("/audit")
				audit.Use(authMiddleware.RequireRoleLevel(5)) // Chef de service minimum
				{
					audit.GET("/logs") // TODO: AuditController.GetLogs

					audit.GET("/emergency-access",
						authMiddleware.RequireRoleLevel(6), // Directeur minimum
						// TODO: AuditController.GetEmergencyAccess
					)
				}
			}

			// ========== EMERGENCY (Break-glass) ==========
			emergency := protected.Group("/emergency")
			emergency.Use(authMiddleware.RequirePermission("emergency:access:hospital"))
			emergency.Use(authMiddleware.RequireMFA())
			{
				emergency.POST("/access") // TODO: EmergencyController.RequestAccess

			}
		}
	}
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
			// Générer un nouveau request ID
			requestID = "req_" + generateID()
		}
		c.Set("request_id", requestID)
		c.Writer.Header().Set("X-Request-ID", requestID)
		c.Next()
	})
}

// generateID génère un ID aléatoire
func generateID() string {
	// TODO: Implémenter avec uuid
	return "random_id"
}
