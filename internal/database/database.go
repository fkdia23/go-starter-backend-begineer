package database

import (
	"fmt"
	"log"
	"start_golang_backend_beginner/internal/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// ConnectDB établit la connexion à la base de données Supabase
func ConnectDB() {
	var err error

	// Configuration GORM
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	// Connexion à PostgreSQL (Supabase)
	DB, err = gorm.Open(postgres.Open(config.AppConfig.SupabaseDBURL), gormConfig)
	if err != nil {
		log.Fatal("Échec de connexion à la base de données:", err)
	}

	// Configuration du pool de connexions
	sqlDB, err := DB.DB()
	if err != nil {
		log.Fatal("Erreur lors de la récupération de l'instance DB:", err)
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	fmt.Println("✅ Connexion à Supabase établie avec succès!")
}

// AutoMigrate exécute les migrations automatiques
func AutoMigrate(models ...interface{}) {
	err := DB.AutoMigrate(models...)
	if err != nil {
		log.Fatal("Erreur lors de la migration:", err)
	}
	fmt.Println("✅ Migrations effectuées avec succès!")
}