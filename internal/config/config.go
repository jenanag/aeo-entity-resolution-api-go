package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultPort                = "8080"
	defaultLogLevel            = "info"
	defaultAppEnv              = "local"
	defaultReadTimeout         = 10 * time.Second
	defaultWriteTimeout        = 35 * time.Second
	defaultProviderCallTimeout = 30 * time.Second
	defaultMaxRequestBodyBytes = int64(32768)
)

type Config struct {
	Port                string
	LogLevel            slog.Level
	AppEnv              string
	ReadTimeout         time.Duration
	WriteTimeout        time.Duration
	ProviderCallTimeout time.Duration
	MaxRequestBodyBytes int64
}

func Load() (Config, error) {
	cfg := Config{
		Port:                getEnv("PORT", defaultPort),
		AppEnv:              getEnv("APP_ENV", defaultAppEnv),
		ReadTimeout:         defaultReadTimeout,
		WriteTimeout:        defaultWriteTimeout,
		ProviderCallTimeout: defaultProviderCallTimeout,
		MaxRequestBodyBytes: defaultMaxRequestBodyBytes,
	}
	var err error
	if cfg.LogLevel, err = parseLogLevel(getEnv("LOG_LEVEL", defaultLogLevel)); err != nil {
		return Config{}, err
	}
	if cfg.ReadTimeout, err = parseDurationEnv("READ_TIMEOUT", defaultReadTimeout); err != nil {
		return Config{}, err
	}
	if cfg.WriteTimeout, err = parseDurationEnv("WRITE_TIMEOUT", defaultWriteTimeout); err != nil {
		return Config{}, err
	}
	if cfg.ProviderCallTimeout, err = parseDurationEnv("PROVIDER_CALL_TIMEOUT", defaultProviderCallTimeout); err != nil {
		return Config{}, err
	}
	if cfg.MaxRequestBodyBytes, err = parseInt64Env("MAX_REQUEST_BODY_BYTES", defaultMaxRequestBodyBytes); err != nil {
		return Config{}, err
	}
	if cfg.MaxRequestBodyBytes <= 0 {
		return Config{}, fmt.Errorf("MAX_REQUEST_BODY_BYTES must be greater than zero")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func parseDurationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration: %w", key, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}
	return d, nil
}

func parseInt64Env(key string, fallback int64) (int64, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	i, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", key, err)
	}
	return i, nil
}

func parseLogLevel(value string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("LOG_LEVEL must be one of debug, info, warn, error")
	}
}
