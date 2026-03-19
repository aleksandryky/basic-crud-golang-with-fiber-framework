package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	AppPort     string
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	JWTSecret   string
	TokenExpiry string
}

func LoadConfig() Config {
	_ = godotenv.Load()

	cfg := Config{
		AppPort:     getEnv("APP_PORT", "3000"),
		DBHost:      getEnv("DB_HOST", "127.0.0.1"),
		DBPort:      getEnv("DB_PORT", "3306"),
		DBUser:      getEnv("DB_USER", "root"),
		DBPassword:  getEnv("DB_PASSWORD", "root"),
		DBName:      getEnv("DB_NAME", "fiber_auth_boilerplate"),
		JWTSecret:   getEnv("JWT_SECRET", "change-this-secret"),
		TokenExpiry: getEnv("TOKEN_EXPIRY", "24h"),
	}

	if cfg.JWTSecret == "change-this-secret" {
		log.Println("warning: using default JWT secret. set JWT_SECRET in .env")
	}

	return cfg
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
