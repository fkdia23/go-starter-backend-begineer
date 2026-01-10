package config

import (
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	// Database
	SupabaseURL   string
	SupabaseKey   string
	SupabaseDBURL string

	// Server
	Port string
	Env  string

	// JWT
	JWTSecret     string
	JWTExpiration time.Duration
}

var AppConfig *Config

// LoadConfig charge les variables d'environnement
func LoadConfig() {
	// Charger le fichier .env
	if err := godotenv.Load(); err != nil {
		log.Println("Aucun fichier .env trouvé, utilisation des variables d'environnement système")
	}

	// Parser JWT Expiration
	jwtExp, err := time.ParseDuration(getEnv("JWT_EXPIRATION", "24h"))
	if err != nil {
		log.Fatal("JWT_EXPIRATION invalide:", err)
	}

	AppConfig = &Config{
		SupabaseURL:   getEnv("SUPABASE_URL", ""),
		SupabaseKey:   getEnv("SUPABASE_ANON_KEY", ""),
		SupabaseDBURL: getEnv("DATABASE_URL", ""),
		Port:          getEnv("PORT", "8080"),
		Env:           getEnv("ENV", "development"),
		JWTSecret:     getEnv("JWT_SECRET", "default-secret-change-me"),
		JWTExpiration: jwtExp,
	}

	// Valider la configuration
	if AppConfig.SupabaseDBURL == "" {
		log.Fatal("SUPABASE_DB_URL est requis")
	}
}

// getEnv récupère une variable d'environnement ou retourne une valeur par défaut
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}