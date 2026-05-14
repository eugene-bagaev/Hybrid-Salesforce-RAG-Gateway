package config

import (
	"os"
)

type Config struct {
	Port          string
	RedisURL      string
	RAGServiceURL string
	JWTSecret     string
}

func LoadConfig() *Config {
	return &Config{
		Port:          getEnv("PORT", "8080"),
		RedisURL:      getEnv("REDIS_URL", "localhost:6379"),
		RAGServiceURL: getEnv("RAG_SERVICE_URL", "http://localhost:8000"),
		JWTSecret:     getEnv("JWT_SECRET", "super_secret_key_for_demo"),
	}
}

func getEnv(key, defaultVal string) string {
	if val, exists := os.LookupEnv(key); exists {
		return val
	}
	return defaultVal
}
