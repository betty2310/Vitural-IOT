// Package config loads device configuration from the environment (.env file).
package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Transport values accepted in TB_TRANSPORT.
const (
	TransportMQTT = "mqtt"
	TransportHTTP = "http"
)

// Config holds every setting the virtual device needs to talk to ThingsBoard.
type Config struct {
	Transport       string        // which telemetry uplink to use: "mqtt" or "http"
	MQTTHost        string        // ThingsBoard MQTT broker host
	MQTTPort        string        // ThingsBoard MQTT broker port (plain TCP, usually 1883)
	HTTPBaseURL     string        // ThingsBoard HTTP base URL, e.g. https://thingsboard.cloud
	DeviceName      string        // name the device registers itself under
	ProvisionKey    string        // device-profile provisioning key
	ProvisionSecret string        // device-profile provisioning secret
	AccessToken     string        // optional device access token; if empty, provisioning supplies one in memory
	Interval        time.Duration // delay between telemetry messages
}

// Load reads the .env file at path (if present) and builds a Config from the
// environment. Variables already exported in the shell take precedence. The
// access token is intentionally read only from the shell environment so the
// device does not depend on token state persisted in .env.
func Load(path string) (*Config, error) {
	accessToken := os.Getenv("TB_ACCESS_TOKEN")

	// Ignore a missing .env file: everything may come from real env vars.
	_ = godotenv.Load(path)

	cfg := &Config{
		Transport:       strings.ToLower(getenv("TB_TRANSPORT", TransportMQTT)),
		MQTTHost:        getenv("TB_MQTT_HOST", "thingsboard.cloud"),
		MQTTPort:        getenv("TB_MQTT_PORT", "1883"),
		HTTPBaseURL:     strings.TrimRight(getenv("TB_HTTP_BASE_URL", "https://thingsboard.cloud"), "/"),
		DeviceName:      getenv("TB_DEVICE_NAME", "my-device-01"),
		ProvisionKey:    os.Getenv("TB_PROVISION_KEY"),
		ProvisionSecret: os.Getenv("TB_PROVISION_SECRET"),
		AccessToken:     accessToken,
	}

	interval, err := time.ParseDuration(getenv("TELEMETRY_INTERVAL", "2s"))
	if err != nil {
		return nil, fmt.Errorf("invalid TELEMETRY_INTERVAL: %w", err)
	}
	cfg.Interval = interval

	if cfg.Transport != TransportMQTT && cfg.Transport != TransportHTTP {
		return nil, fmt.Errorf("invalid TB_TRANSPORT %q: must be %q or %q", cfg.Transport, TransportMQTT, TransportHTTP)
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
