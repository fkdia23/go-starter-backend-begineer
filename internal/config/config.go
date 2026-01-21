package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

// Config structure de configuration de l'application
type Config struct {
	Env           string
	Port          string
	SupabaseDBURL string
	JWTSecret     string
}

// AppConfig instance globale de configuration
var AppConfig Config

// LoadConfig charge la configuration depuis les variables d'environnement
func LoadConfig() {
	// Charger le fichier .env
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  Fichier .env non trouvé, utilisation des variables d'environnement système")
	}

	// Charger les variables d'environnement
	AppConfig = Config{
		Env:           getEnv("GIN_MODE", "debug"),
		Port:          getEnv("PORT", "8080"),
		SupabaseDBURL: buildSupabaseURL(),
		JWTSecret:     getEnv("JWT_SECRET", ""),
	}

	// Valider la configuration
	if err := validateConfig(); err != nil {
		log.Fatalf("❌ Configuration invalide: %v", err)
	}
}

// buildSupabaseURL construit l'URL de connexion Supabase
func buildSupabaseURL() string {
	// Vérifier si SUPABASE_DB_URL existe déjà
	if url := os.Getenv("SUPABASE_DB_URL"); url != "" {
		return url
	}

	// Sinon, construire depuis les composants
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "")
	dbname := getEnv("DB_NAME", "postgres")
	sslmode := getEnv("DB_SSLMODE", "require")

	return "host=" + host +
		" port=" + port +
		" user=" + user +
		" password=" + password +
		" dbname=" + dbname +
		" sslmode=" + sslmode
}

// validateConfig valide la configuration
func validateConfig() error {
	if AppConfig.JWTSecret == "" || AppConfig.JWTSecret == "your-secret-key-change-in-production" {
		log.Fatal("❌ JWT_SECRET doit être défini dans .env et ne pas être la valeur par défaut")
	}

	if AppConfig.SupabaseDBURL == "" {
		log.Fatal("❌ Les informations de connexion à la base de données doivent être définies")
	}

	return nil
}

// getEnv récupère une variable d'environnement avec une valeur par défaut
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
