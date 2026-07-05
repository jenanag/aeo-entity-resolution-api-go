package config

import (
	"log/slog"
	"testing"
	"time"
)

func TestLoadDefaultsAndOverrides(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("APP_ENV", "")
	t.Setenv("LOG_LEVEL", "")
	t.Setenv("READ_TIMEOUT", "")
	t.Setenv("WRITE_TIMEOUT", "")
	t.Setenv("PROVIDER_CALL_TIMEOUT", "")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != defaultPort || cfg.AppEnv != defaultAppEnv || cfg.LogLevel != slog.LevelInfo || cfg.MaxRequestBodyBytes != defaultMaxRequestBodyBytes {
		t.Fatalf("unexpected defaults %#v", cfg)
	}

	t.Setenv("PORT", "9090")
	t.Setenv("APP_ENV", "test")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("READ_TIMEOUT", "2s")
	t.Setenv("WRITE_TIMEOUT", "3s")
	t.Setenv("PROVIDER_CALL_TIMEOUT", "4s")
	t.Setenv("MAX_REQUEST_BODY_BYTES", "1234")
	cfg, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "9090" || cfg.AppEnv != "test" || cfg.LogLevel != slog.LevelDebug || cfg.ReadTimeout != 2*time.Second || cfg.WriteTimeout != 3*time.Second || cfg.ProviderCallTimeout != 4*time.Second || cfg.MaxRequestBodyBytes != 1234 {
		t.Fatalf("unexpected overrides %#v", cfg)
	}
}

func TestLoadInvalidEnvironment(t *testing.T) {
	cases := []struct {
		key   string
		value string
	}{
		{"LOG_LEVEL", "verbose"},
		{"READ_TIMEOUT", "bad"},
		{"WRITE_TIMEOUT", "0s"},
		{"PROVIDER_CALL_TIMEOUT", "-1s"},
		{"MAX_REQUEST_BODY_BYTES", "bad"},
		{"MAX_REQUEST_BODY_BYTES", "0"},
	}
	for _, tc := range cases {
		t.Run(tc.key+tc.value, func(t *testing.T) {
			t.Setenv("LOG_LEVEL", "")
			t.Setenv("READ_TIMEOUT", "")
			t.Setenv("WRITE_TIMEOUT", "")
			t.Setenv("PROVIDER_CALL_TIMEOUT", "")
			t.Setenv("MAX_REQUEST_BODY_BYTES", "")
			t.Setenv(tc.key, tc.value)
			if _, err := Load(); err == nil {
				t.Fatalf("expected error for %s=%s", tc.key, tc.value)
			}
		})
	}
}

func TestParseHelpers(t *testing.T) {
	if getEnv("MISSING_ENV_FOR_TEST", "fallback") != "fallback" {
		t.Fatal("fallback not used")
	}
	for _, level := range []string{"info", "warn", "warning", "error"} {
		if _, err := parseLogLevel(level); err != nil {
			t.Fatalf("level %s: %v", level, err)
		}
	}
}
