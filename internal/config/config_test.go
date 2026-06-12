package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadIgnoresAccessTokenFromEnvFile(t *testing.T) {
	unsetEnv(t,
		"TB_ACCESS_TOKEN",
		"TB_PROVISION_KEY",
		"TB_PROVISION_SECRET",
		"TB_DEVICE_NAME",
		"TB_TRANSPORT",
		"TB_MQTT_HOST",
		"TB_MQTT_PORT",
		"TB_HTTP_BASE_URL",
		"TELEMETRY_INTERVAL",
	)

	envPath := filepath.Join(t.TempDir(), ".env")
	err := os.WriteFile(envPath, []byte(`
TB_ACCESS_TOKEN=token-from-file
TB_PROVISION_KEY=provision-key
TB_PROVISION_SECRET=provision-secret
`), 0o600)
	if err != nil {
		t.Fatalf("write .env: %v", err)
	}

	cfg, err := Load(envPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.AccessToken != "" {
		t.Fatalf("AccessToken = %q, want empty token from .env ignored", cfg.AccessToken)
	}
}

func TestLoadAcceptsAccessTokenFromShellEnvironment(t *testing.T) {
	unsetEnv(t,
		"TB_PROVISION_KEY",
		"TB_PROVISION_SECRET",
		"TB_DEVICE_NAME",
		"TB_TRANSPORT",
		"TB_MQTT_HOST",
		"TB_MQTT_PORT",
		"TB_HTTP_BASE_URL",
		"TELEMETRY_INTERVAL",
	)
	t.Setenv("TB_ACCESS_TOKEN", "token-from-shell")

	cfg, err := Load(filepath.Join(t.TempDir(), ".env"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.AccessToken != "token-from-shell" {
		t.Fatalf("AccessToken = %q, want shell token", cfg.AccessToken)
	}
}

func TestLoadDoesNotRequireAuthCredentials(t *testing.T) {
	unsetEnv(t,
		"TB_ACCESS_TOKEN",
		"TB_PROVISION_KEY",
		"TB_PROVISION_SECRET",
		"TB_DEVICE_NAME",
		"TB_TRANSPORT",
		"TB_MQTT_HOST",
		"TB_MQTT_PORT",
		"TB_HTTP_BASE_URL",
		"TELEMETRY_INTERVAL",
	)

	cfg, err := Load(filepath.Join(t.TempDir(), ".env"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.AccessToken != "" {
		t.Fatalf("AccessToken = %q, want empty", cfg.AccessToken)
	}
	if cfg.ProvisionKey != "" || cfg.ProvisionSecret != "" {
		t.Fatalf("provision credentials = %q/%q, want empty", cfg.ProvisionKey, cfg.ProvisionSecret)
	}
}

func unsetEnv(t *testing.T, keys ...string) {
	t.Helper()

	type envValue struct {
		value string
		ok    bool
	}

	original := make(map[string]envValue, len(keys))
	for _, key := range keys {
		value, ok := os.LookupEnv(key)
		original[key] = envValue{value: value, ok: ok}
		if err := os.Unsetenv(key); err != nil {
			t.Fatalf("unset %s: %v", key, err)
		}
	}

	t.Cleanup(func() {
		for _, key := range keys {
			value := original[key]
			if !value.ok {
				_ = os.Unsetenv(key)
				continue
			}
			_ = os.Setenv(key, value.value)
		}
	})
}
