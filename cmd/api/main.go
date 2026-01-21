package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"start_golang_backend_beginner/internal/config"
	"start_golang_backend_beginner/internal/controllers"
	"start_golang_backend_beginner/internal/database"
	"start_golang_backend_beginner/internal/middleware"
	"start_golang_backend_beginner/internal/routes"
	"start_golang_backend_beginner/internal/service"
	"start_golang_backend_beginner/pkg/utils"

	_ "start_golang_backend_beginner/docs" // Import Swagger docs
)

// @title Hospital Platform API
// @version 1.0
// @description API multi-tenant avec RBAC pour plateforme hospitalière
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.hospital-platform.com/support
// @contact.email support@hospital-platform.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" suivi d'un espace et du JWT token

func main() {
	// 1. Charger la configuration
	fmt.Println("🔧 Chargement de la configuration...")
	config.LoadConfig()
	fmt.Println("✅ Configuration chargée")
	fmt.Println("ℹ️  ENV =", config.AppConfig.Env)

	// 2. Connexion à la base de données
	fmt.Println("🔌 Connexion à la base de données Supabase...")
	database.ConnectDB()

	// 3. Auto-migration + Seed en DEV uniquement
	if config.AppConfig.Env != "production" {
		fmt.Println("🔄 Exécution des migrations...")
		database.AutoMigrate()
		fmt.Println("✅ Migrations terminées")

		// 4. Seed des données de test
		fmt.Println("🌱 Vérification des données de test...")
		if err := database.SeedTestData(); err != nil {
			log.Printf("⚠️  Erreur lors du seed: %v", err)
		}
		fmt.Println("✅ Données de test prêtes")
	}

	// 5. Configurer Gin
	if config.AppConfig.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 6. Initialiser les services
	jwtManager := utils.NewJWTManager(
		config.AppConfig.JWTSecret,
		30*time.Minute, // Access token: 30 min
		168*time.Hour,  // Refresh token: 7 jours
		"hospital-platform",
	)
	authService := service.NewAuthService(database.DB, jwtManager)

	// 7. Middlewares
	authMiddleware := middleware.NewAuthMiddleware(jwtManager)
	tenantIsolationMiddleware := middleware.NewTenantIsolationMiddleware(database.DB)

	// 8. Controllers
	authController := controllers.NewAuthController(authService)
	userController := controllers.NewUserController(database.DB)
	roleController := controllers.NewRoleController(database.DB)
	permissionController := controllers.NewPermissionController(database.DB)
	tenantController := controllers.NewTenantController(database.DB)

	// 9. Router
	router := gin.Default()
	routes.SetupMiddlewares(router)
	routes.SetupRoutes(
		router,
		authController,
		userController,
		roleController,
		permissionController,
		tenantController,
		authMiddleware,
		tenantIsolationMiddleware,
	)

	// 10. Démarrer le serveur
	server := &http.Server{
		Addr:           ":" + config.AppConfig.Port,
		Handler:        router,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Affichage du banner
	printBanner()

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("❌ Échec du démarrage du serveur: %v", err)
	}
}

// printBanner affiche le banner de démarrage
func printBanner() {
	banner := `
============================================================
🚀 Hospital Platform API v1.0
============================================================
🌐 Server running on: http://localhost:` + config.AppConfig.Port + `
📚 Swagger docs: http://localhost:` + config.AppConfig.Port + `/swagger/index.html
🏥 Multi-tenant RBAC enabled
🔐 JWT authentication active
============================================================
`
	fmt.Println(banner)

	if config.AppConfig.Env != "production" {
		testCredentials := `
👤 Test Credentials:
   Admin:         admin@hospital-platform.fr        / Admin@2024!
   Super Dir:     directeur.general@health-group.fr / SuperDir@2024!
   Médecin HUP:   dr.dupont@hospital.fr             / Medecin@2024!
   Médecin Multi: dr.bernard@health-group.fr        / Medecin@2024!
   Infirmier:     marie.martin@hospital.fr          / Infirmier@2024!

📖 Quick Start:
   1. Health:      curl http://localhost:` + config.AppConfig.Port + `/health
   2. Login:       curl -X POST http://localhost:` + config.AppConfig.Port + `/api/v1/auth/login \
                   -H "Content-Type: application/json" \
                   -d '{"email":"admin@hospital-platform.fr","password":"Admin@2024!"}'
   3. Swagger:     http://localhost:` + config.AppConfig.Port + `/swagger/index.html
   4. My Tenants:  curl http://localhost:` + config.AppConfig.Port + `/api/v1/tenants/my-tenants \
                   -H "Authorization: Bearer YOUR_TOKEN"

🔑 New Endpoints:
   GET  /api/v1/tenants/my-tenants       → Mes tenants accessibles
   GET  /api/v1/admin/roles              → Liste des rôles
   GET  /api/v1/admin/roles/:id          → Détails d'un rôle
   GET  /api/v1/admin/permissions        → Liste des permissions
   GET  /api/v1/admin/tenants            → Liste des tenants (Admin)
` + strings.Repeat("=", 60)

		fmt.Println(testCredentials)
	}

	fmt.Println()
}
