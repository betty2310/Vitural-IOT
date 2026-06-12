// Command device is a virtual IoT device for Labs 1 and 2 (IT6130):
// it provisions itself on ThingsBoard over MQTT, streams simulated telemetry
// over MQTT or HTTP (selected by the TB_TRANSPORT env variable), and answers
// server-side RPC commands sent by the Lab 2 server CLI — setLight (one-way)
// and sayHelloWorld (two-way).
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/betty/iot-vit/internal/config"
	"github.com/betty/iot-vit/internal/logcolor"
	"github.com/betty/iot-vit/internal/provision"
	"github.com/betty/iot-vit/internal/sensor"
	"github.com/betty/iot-vit/internal/tbrpc"
	"github.com/betty/iot-vit/internal/tokenstore"
	"github.com/betty/iot-vit/internal/transport"
)

const (
	envFile        = ".env"
	tokenStoreFile = ".device-tokens.json"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(logger, os.Args[1:]); err != nil {
		logger.Error("device stopped", "error", err)
		os.Exit(1)
	}
}

type cliOptions struct {
	clientName string
}

func parseCLI(args []string) (cliOptions, error) {
	flags := flag.NewFlagSet("device", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var opts cliOptions
	flags.StringVar(&opts.clientName, "client-name", "", "ThingsBoard client/device name to virtualize")
	flags.StringVar(&opts.clientName, "client", "", "alias for -client-name")

	if err := flags.Parse(args); err != nil {
		return cliOptions{}, err
	}

	clientNameProvided := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "client-name" || f.Name == "client" {
			clientNameProvided = true
		}
	})

	positional := flags.Args()
	if len(positional) > 1 {
		return cliOptions{}, fmt.Errorf("usage: device [-client-name name] [client-name]")
	}
	if len(positional) == 1 {
		if clientNameProvided {
			return cliOptions{}, fmt.Errorf("client name provided both as a flag and a positional argument")
		}
		clientNameProvided = true
		opts.clientName = positional[0]
	}

	opts.clientName = strings.TrimSpace(opts.clientName)
	if clientNameProvided && opts.clientName == "" {
		return cliOptions{}, fmt.Errorf("client name cannot be empty")
	}

	return opts, nil
}

func run(logger *slog.Logger, args []string) error {
	opts, err := parseCLI(args)
	if err != nil {
		return err
	}

	cfg, err := config.Load(envFile)
	if err != nil {
		return err
	}
	if opts.clientName != "" {
		cfg.DeviceName = opts.clientName
	}

	accessTokenSource := ""
	if cfg.AccessToken != "" {
		accessTokenSource = "environment"
	}

	tokens := tokenstore.New(tokenStoreFile)
	if cfg.AccessToken == "" {
		if token, ok, err := tokens.Get(cfg.DeviceName); err != nil {
			return err
		} else if ok {
			cfg.AccessToken = token
			accessTokenSource = "local store"
		}
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Bài tập 1: provision over MQTT when no access token was provided.
	if cfg.AccessToken == "" {
		if cfg.ProvisionKey == "" || cfg.ProvisionSecret == "" {
			return fmt.Errorf("no access token for %q in %s and no provisioning credentials in %s or the environment",
				cfg.DeviceName, tokenStoreFile, envFile)
		}

		logger.Info("no access token found, provisioning via MQTT",
			"device", cfg.DeviceName, "host", cfg.MQTTHost)
		token, err := provision.ViaMQTT(ctx, cfg.MQTTHost, cfg.MQTTPort,
			cfg.DeviceName, cfg.ProvisionKey, cfg.ProvisionSecret)
		if err != nil {
			return err
		}
		cfg.AccessToken = token
		if err := tokens.Put(cfg.DeviceName, token); err != nil {
			return err
		}
		logger.Info("provisioned successfully, token saved to local store",
			"device", cfg.DeviceName, "file", tokenStoreFile)
	} else {
		logger.Info("using access token", "device", cfg.DeviceName, "source", accessTokenSource)
	}

	// Bài tập 2 or 3: pick the telemetry uplink from TB_TRANSPORT.
	var sender transport.Sender
	var mqttSender *transport.MQTT
	switch cfg.Transport {
	case config.TransportMQTT:
		mqttSender, err = transport.NewMQTT(cfg.MQTTHost, cfg.MQTTPort, cfg.DeviceName, cfg.AccessToken)
		if err != nil {
			return err
		}
		sender = mqttSender
	case config.TransportHTTP:
		sender = transport.NewHTTP(cfg.HTTPBaseURL, cfg.AccessToken)
	}
	defer sender.Close()

	// Lab 2 · Bài tập 4: listen for server-side RPC. ThingsBoard delivers RPC
	// over MQTT, so reuse the telemetry session when it is MQTT and open a
	// dedicated MQTT connection when telemetry goes over HTTP.
	// RPC lines get their own colored logger so they stand out between
	// telemetry sends; color only when stderr is a real terminal.
	rpcLogger := logger
	if logcolor.IsTerminal(os.Stderr) {
		rpcLogger = slog.New(slog.NewTextHandler(logcolor.Writer{Out: os.Stderr, Color: logcolor.BoldCyan}, nil))
	}
	rpcLogger = rpcLogger.With("component", "rpc")

	var rpcListener *tbrpc.DeviceListener
	if mqttSender != nil {
		rpcListener, err = tbrpc.StartDeviceListenerOnClient(ctx, mqttSender.Client(), cfg.DeviceName, rpcLogger)
	} else {
		rpcListener, err = tbrpc.StartDeviceListener(ctx, tbrpc.DeviceListenerConfig{
			Host:        cfg.MQTTHost,
			Port:        cfg.MQTTPort,
			DeviceName:  cfg.DeviceName,
			AccessToken: cfg.AccessToken,
		}, rpcLogger)
	}
	if err != nil {
		return err
	}
	defer rpcListener.Close()
	rpcLogger.Info("RPC listener started", "topic", tbrpc.DeviceRPCRequestTopic)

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
