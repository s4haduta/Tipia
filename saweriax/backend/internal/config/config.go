package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type AppConfig struct {
	Port        string
	DatabaseURL string
	Env         string
	MediaDir    string
	CORSOrigins []string
}

func Load() AppConfig {
	_ = godotenv.Load()
	cfg := AppConfig{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://saweriax:saweriax@localhost:5432/saweriax?sslmode=disable"),
		Env:         getEnv("APP_ENV", "development"),
		MediaDir:    getEnv("MEDIA_DIR", "./uploads"),
		CORSOrigins: splitAndTrim(getEnv("CORS_ORIGINS", "*")),
	}
	if err := os.MkdirAll(cfg.MediaDir, 0755); err != nil {
		log.Printf("failed to create media dir: %v", err)
	}
	return cfg
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func splitAndTrim(s string) []string {
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	if len(result) == 0 {
		return []string{"*"}
	}
	return result
}
