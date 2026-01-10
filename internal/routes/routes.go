package routes

import (
	"start_golang_backend_beginner/internal/controllers"
	"start_golang_backend_beginner/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// SetupRoutes configure toutes les routes de l'application
func SetupRoutes(router *gin.Engine, userController *controllers.UserController) {
	// Middlewares globaux
	router.Use(middleware.CORS())
	router.Use(middleware.ErrorHandler())

	// Route de santé
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "OK",
			"message": "API is running",
		})
	})

	// Documentation Swagger
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Groupe API v1
	v1 := router.Group("/api/v1")
	{
		// Routes publiques (sans authentification)
		users := v1.Group("/users")
		{
			users.POST("/register", userController.Register)
			users.POST("/login", userController.Login)
		}

		// Routes protégées (avec authentification)
		protected := v1.Group("/users")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("", userController.GetAllUsers)
			protected.GET("/:id", userController.GetUser)
			protected.PUT("/:id", userController.UpdateUser)
			protected.DELETE("/:id", userController.DeleteUser)
		}
	}
}