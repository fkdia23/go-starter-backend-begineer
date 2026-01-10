package main

import (
	"fmt"
	"log"
	"start_golang_backend_beginner/internal/config"
	"start_golang_backend_beginner/internal/controllers"
	"start_golang_backend_beginner/internal/database"
	"start_golang_backend_beginner/internal/models"
	"start_golang_backend_beginner/internal/routes"

	_ "start_golang_backend_beginner/docs" // Import Swagger docs

	"github.com/gin-gonic/gin"
)

// @title API Backend Go + Gin + GORM + Supabase
// @version 1.0
// @description API RESTful avec authentification JWT
// @termsOfService http://swagger.io/terms/

// @contact.name Support API
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Entrez "Bearer {token}" pour s'authentifier

func main() {
	// Charger la configuration
	config.LoadConfig()
	fmt.Println("✅ Configuration chargée")

	// Connexion à la base de données
	database.ConnectDB()

	// Auto-migration des modèles
	database.AutoMigrate(&models.User{})

	// Initialiser le repository
	userRepo := models.NewUserRepository(database.DB)

	// Initialiser le contrôleur
	userController := controllers.NewUserController(userRepo)

	// Configurer Gin
	if config.AppConfig.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := gin.Default()

	// Configurer les routes
	routes.SetupRoutes(router, userController)

	// Démarrer le serveur
	port := fmt.Sprintf(":%s", config.AppConfig.Port)
	fmt.Printf("🚀 Serveur démarré sur le port %s\n", config.AppConfig.Port)
	fmt.Printf("📚 Documentation Swagger disponible sur http://localhost%s/swagger/index.html\n", port)

	if err := router.Run(port); err != nil {
		log.Fatal("Impossible de démarrer le serveur:", err)
	}
}