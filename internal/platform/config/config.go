package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Log      LogConfig
}

type AppConfig struct {
	Name string
	Env  string
	Port int
}

type DatabaseConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

type RedisConfig struct {
	URL string
}

type LogConfig struct {
	Level string
}

func Load() (Config, error) {
	port, err := getInt("HTTP_PORT", 8080)
	if err != nil {
		return Config{}, fmt.Errorf("invalid HTTP_PORT: %w", err)
	}

	maxConns, err := getInt32("DB_MAX_CONNS", 10)
	if err != nil {
		return Config{}, fmt.Errorf("invalid DB_MAX_CONNS: %w", err)
	}

	minConns, err := getInt32("DB_MIN_CONNS", 2)
	if err != nil {
		return Config{}, fmt.Errorf("invalid DB_MIN_CONNS: %w", err)
	}

	maxConnLifetime, err := getDuration(
		"DB_MAX_CONN_LIFETIME",
		30*time.Minute,
	)
	if err != nil {
		return Config{}, fmt.Errorf(
			"invalid DB_MAX_CONN_LIFETIME: %w",
			err,
		)
	}

	maxConnIdleTime, err := getDuration(
		"DB_MAX_CONN_IDLE_TIME",
		5*time.Minute,
	)
	if err != nil {
		return Config{}, fmt.Errorf(
			"invalid DB_MAX_CONN_IDLE_TIME: %w",
			err,
		)
	}

	cfg := Config{
		App: AppConfig{
			Name: getString("APP_NAME", "money-transfer"),
			Env:  getString("APP_ENV", "development"),
			Port: port,
		},

		Database: DatabaseConfig{
			URL: getString(
				"DATABASE_URL",
				"postgres://postgres:postgres@localhost:5432/money_transfer?sslmode=disable",
			),
			MaxConns:        maxConns,
			MinConns:        minConns,
			MaxConnLifetime: maxConnLifetime,
			MaxConnIdleTime: maxConnIdleTime,
		},

		Redis: RedisConfig{
			URL: getString(
				"REDIS_URL",
				"redis://localhost:6379/0",
			),
		},

		Log: LogConfig{
			Level: getString("LOG_LEVEL", "info"),
		},
	}

	return cfg, nil
}

func getString(key, fallback string) string {
	value := os.Getenv(key)

	if value == "" {
		return fallback
	}

	return value
}

func getInt(key string, fallback int) (int, error) {
	value := os.Getenv(key)

	if value == "" {
		return fallback, nil
	}

	return strconv.Atoi(value)
}

func getInt32(key string, fallback int32) (int32, error) {
	value := os.Getenv(key)

	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, err
	}

	return int32(parsed), nil
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(key)

	if value == "" {
		return fallback, nil
	}

	return time.ParseDuration(value)
}
