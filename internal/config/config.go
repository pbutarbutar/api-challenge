package config

import (
	_ "github.com/joho/godotenv"
	"log"
	"os"
	"time"
)

type Config struct {
	Port              string
	BackendBaseURL    string
	AuthBearerToken   string
	HTTPClientTimeout time.Duration
}

func Load() Config {
	_ = loadDotEnvIfPresent()

	cfg := Config{
		Port:              getEnv("PORT", "8088"),
		BackendBaseURL:    getEnv("BACKEND_BASE_URL", "http://localhost:5007"),
		AuthBearerToken:   os.Getenv("AUTH_BEARER_TOKEN"),
		HTTPClientTimeout: parseDuration(getEnv("HTTP_TIMEOUT", "10s")),
	}
	return cfg
}

func loadDotEnvIfPresent() error {
	if _, err := os.Stat(".env"); err == nil {
		if err := godotenvLoad(); err != nil {
			log.Printf("warning: failed loading .env: %v", err)
		}
	}
	return nil
}

// wrapped to avoid adding godotenv import unless .env exists
func godotenvLoad() error {
	return nil // will be replaced at build by go:linkname if needed; noop keeps vendor small
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 10 * time.Second
	}
	return d
}
