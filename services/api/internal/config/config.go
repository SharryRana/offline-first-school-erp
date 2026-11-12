package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
)

type Config struct {
	AppEnv         string
	Port           string
	LogLevel       string
	AllowedOrigins string

	PostgresURL string

	ValkeyAddr     string
	ValkeyPassword string
	ValkeyDB       string
}

func Load() (Config, error) {
	cfg := Config{
		AppEnv:         getOrDefault("APP_ENV", "development"),
		Port:           getOrDefault("API_PORT", "8080"),
		LogLevel:       getOrDefault("API_LOG_LEVEL", "debug"),
		AllowedOrigins: getOrDefault("API_ALLOWED_ORIGINS", "http://localhost:5173"),
		PostgresURL:    postgresURL(),
		ValkeyAddr:     getOrDefault("VALKEY_ADDR", "localhost:6379"),
		ValkeyPassword: getOrDefault("VALKEY_PASSWORD", ""),
		ValkeyDB:       getOrDefault("VALKEY_DB", "0"),
	}

	if cfg.PostgresURL == "" {
		return Config{}, fmt.Errorf("postgres configuration is missing")
	}

	return cfg, nil
}

func postgresURL() string {
	direct := os.Getenv("POSTGRES_URL")
	if direct != "" {
		return direct
	}

	host := getOrDefault("POSTGRES_HOST", "localhost")
	port := getOrDefault("POSTGRES_PORT", "5432")
	db := getOrDefault("POSTGRES_DB", "school_erp")
	user := getOrDefault("POSTGRES_USER", "school_erp")
	pass := getOrDefault("POSTGRES_PASSWORD", "school_erp")
	ssl := getOrDefault("POSTGRES_SSLMODE", "disable")

	return (&url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(user, pass),
		Host:     net.JoinHostPort(host, port),
		Path:     "/" + db,
		RawQuery: url.Values{"sslmode": {ssl}}.Encode(),
	}).String()
}

func getOrDefault(key string, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}
