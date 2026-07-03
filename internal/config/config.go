package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Port     int
	DBHost   string
	DBPort   int
	DBName   string
	DBUser   string
	DBPass   string
}

func Load() Config {
	port := envInt("PORT", 8080)
	dbPort := envInt("DB_PORT", 5432)

	return Config{
		Port:     port,
		DBHost:   envString("DB_HOST", "localhost"),
		DBPort:   dbPort,
		DBName:   envString("DB_NAME", "goapi"),
		DBUser:   envString("DB_USERNAME", "postgres"),
		DBPass:   envString("DB_PASSWORD", "postgres"),
	}
}

func (c Config) DatabaseURL() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%d/%s?sslmode=disable",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName,
	)
}

func envString(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}
