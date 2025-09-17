package config

import (
	"os"
)

type Config struct {
	Env       string
	HTTP      struct{ Port string }
	DB        struct{ DSN string }
	JWT       struct{ Secret string }
	RedisAddr string
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func Load() *Config {
	var c Config
	c.Env = getenv("APP_ENV", "dev")
	c.HTTP.Port = getenv("PORT", "8080")
	c.DB.DSN = getenv("DB_DSN", "postgres://postgres:postgres@localhost:5432/uceff?sslmode=disable")
	c.JWT.Secret = getenv("JWT_SECRET", "dev-secret-change-me")
	c.RedisAddr = getenv("REDIS_ADDR", "localhost:6379")
	return &c
}
