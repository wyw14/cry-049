package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	HTTPAddr           string
	Env                string
	LogLevel           string
	LogFormat          string
	DatabaseURL        string
	DatabaseHost       string
	DatabasePort       int
	DatabaseUser       string
	DatabasePassword   string
	DatabaseName       string
	DatabaseSSLMode    string
	DatabaseMaxConns   int
	StorageRoot        string
	StorageMaxBytes    int64
	AllowedMimeTypes   []string
	AllowedUploadBytes int64
	JWTSecret          string
	CORSAllowedOrigins []string
	ShutdownTimeout    time.Duration
	ReadTimeout        time.Duration
	WriteTimeout       time.Duration
	AdapterMode        string
	FrontendDist       string
}

func Load() (*Config, error) {
	cfg := &Config{
		HTTPAddr:           getEnv("HTTP_ADDR", ":8080"),
		Env:                getEnv("APP_ENV", "dev"),
		LogLevel:           getEnv("LOG_LEVEL", "info"),
		LogFormat:          getEnv("LOG_FORMAT", "json"),
		DatabaseHost:       getEnv("DB_HOST", "localhost"),
		DatabasePort:       getEnvInt("DB_PORT", 5432),
		DatabaseUser:       getEnv("DB_USER", "pattern"),
		DatabasePassword:   getEnv("DB_PASSWORD", "pattern"),
		DatabaseName:       getEnv("DB_NAME", "pattern_platform"),
		DatabaseSSLMode:    getEnv("DB_SSLMODE", "disable"),
		DatabaseMaxConns:   getEnvInt("DB_MAX_CONNS", 10),
		DatabaseURL:        getEnv("DATABASE_URL", ""),
		StorageRoot:        getEnv("STORAGE_ROOT", "./var/storage"),
		StorageMaxBytes:    int64(getEnvInt("STORAGE_MAX_BYTES", 200*1024*1024)),
		AllowedMimeTypes:   strings.Split(getEnv("ALLOWED_MIME_TYPES", "image/png,image/jpeg,image/webp"), ","),
		AllowedUploadBytes: int64(getEnvInt("ALLOWED_UPLOAD_BYTES", 20*1024*1024)),
		JWTSecret:          getEnv("JWT_SECRET", "local-dev-secret-change-me"),
		CORSAllowedOrigins: strings.Split(getEnv("CORS_ORIGINS", "http://localhost:5173,http://localhost:8080"), ","),
		ShutdownTimeout:    getEnvDuration("SHUTDOWN_TIMEOUT", 30*time.Second),
		ReadTimeout:        getEnvDuration("READ_TIMEOUT", 15*time.Second),
		WriteTimeout:       getEnvDuration("WRITE_TIMEOUT", 30*time.Second),
		AdapterMode:        getEnv("ADAPTER_MODE", "memory"),
		FrontendDist:       getEnv("FRONTEND_DIST", ""),
	}
	if cfg.DatabaseURL == "" {
		cfg.DatabaseURL = fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
			cfg.DatabaseUser, cfg.DatabasePassword, cfg.DatabaseHost,
			cfg.DatabasePort, cfg.DatabaseName, cfg.DatabaseSSLMode)
	}
	return cfg, nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return def
}

func getEnvDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return def
}
