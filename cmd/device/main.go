// Command device is a virtual IoT device for Lab 1 (IT6130):
// it provisions itself on ThingsBoard over MQTT, then streams simulated
// telemetry over MQTT or HTTP, selected by the TB_TRANSPORT env variable.
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/betty/iot-vit/internal/config"
	"github.com/betty/iot-vit/internal/provision"
	"github.com/betty/iot-vit/internal/sensor"
	"github.com/betty/iot-vit/internal/transport"
)

const envFile = ".env"

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(logger); err != nil {
		logger.Error("device stopped", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load(envFile)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Bài tập 1: provision over MQTT only when the device has no identity yet.
	if cfg.AccessToken == "" {
		logger.Info("no access token found, provisioning via MQTT",
			"device", cfg.DeviceName, "host", cfg.MQTTHost)
		token, err := provision.ViaMQTT(ctx, cfg.MQTTHost, cfg.MQTTPort,
			cfg.DeviceName, cfg.ProvisionKey, cfg.ProvisionSecret)
		if err != nil {
			return err
		}
		cfg.AccessToken = token
		if err := config.SaveAccessToken(envFile, token); err != nil {
			return err
		}
		logger.Info("provisioned successfully, token saved to .env")
	} else {
		logger.Info("reusing existing access token from .env", "device", cfg.DeviceName)
	}

	// Bài tập 2 or 3: pick the telemetry uplink from TB_TRANSPORT.
	var sender transport.Sender
	switch cfg.Transport {
	case config.TransportMQTT:
		sender, err = transport.NewMQTT(cfg.MQTTHost, cfg.MQTTPort, cfg.DeviceName, cfg.AccessToken)
		if err != nil {
			return err
		}
	case config.TransportHTTP:
		sender = transport.NewHTTP(cfg.HTTPBaseURL, cfg.AccessToken)
	}
	defer sender.Close()

	logger.Info("telemetry started", "transport", sender.Name(), "interval", cfg.Interval.String())
	sendLoop(ctx, logger.With("transport", sender.Name()), sender, cfg.Interval)
	logger.Info("shutdown complete")
	return nil
}

// sendLoop emits one sensor reading per tick until the context is cancelled.
func sendLoop(ctx context.Context, logger *slog.Logger, s transport.Sender, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		reading := sensor.Next()
		payload, err := json.Marshal(reading)
		if err != nil {
			logger.Error("marshal reading", "error", err)
			return
		}
		if err := s.Send(payload); err != nil {
			logger.Error("send telemetry", "error", err)
		} else {
			logger.Info("sent", "temperature", reading.Temperature, "humidity", reading.Humidity)
		}

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
