// Package tbrpc contains the ThingsBoard RPC pieces used by the lab.
package tbrpc

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	DeviceRPCRequestTopic  = "v1/devices/me/rpc/request/+"
	ShortRPCRequestTopic   = "v2/r/req/+"
	deviceRPCRequestPrefix = "v1/devices/me/rpc/request/"
	shortRPCRequestPrefix  = "v2/r/req/"
	deviceRPCResponseBase  = "v1/devices/me/rpc/response/"
	shortRPCResponseBase   = "v2/r/res/"
)

// DeviceCommand is the JSON body ThingsBoard sends to the device over MQTT.
type DeviceCommand struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

// DeviceListenerConfig contains the MQTT connection settings for server-side RPC.
type DeviceListenerConfig struct {
	Host        string
	Port        string
	DeviceName  string
	AccessToken string
}

// DeviceListener owns the MQTT connection used to receive server-side RPC calls.
type DeviceListener struct {
	client            mqtt.Client
	disconnectOnClose bool
}

// StartDeviceListener subscribes to the ThingsBoard server-side RPC request topic.
func StartDeviceListener(ctx context.Context, cfg DeviceListenerConfig, logger *slog.Logger) (*DeviceListener, error) {
	if logger == nil {
		logger = slog.Default()
	}
	if strings.TrimSpace(cfg.Host) == "" {
		return nil, fmt.Errorf("MQTT host cannot be empty")
	}
	if strings.TrimSpace(cfg.Port) == "" {
		return nil, fmt.Errorf("MQTT port cannot be empty")
	}
	if strings.TrimSpace(cfg.AccessToken) == "" {
		return nil, fmt.Errorf("access token cannot be empty")
	}

	opts := mqtt.NewClientOptions().
		AddBroker(fmt.Sprintf("tcp://%s:%s", cfg.Host, cfg.Port)).
		SetClientID("rpc-" + cfg.DeviceName).
		SetUsername(cfg.AccessToken).
		SetConnectTimeout(10 * time.Second).
		SetAutoReconnect(true)

	client := mqtt.NewClient(opts)
	if tok := client.Connect(); tok.Wait() && tok.Error() != nil {
		return nil, fmt.Errorf("connect MQTT RPC client: %w", tok.Error())
	}

	listener := &DeviceListener{client: client, disconnectOnClose: true}
	if err := listener.subscribe(cfg.DeviceName, logger); err != nil {
		client.Disconnect(250)
		return nil, err
	}

	go func() {
		<-ctx.Done()
		listener.Close()
	}()

	return listener, nil
}

// StartDeviceListenerOnClient subscribes for server-side RPC on an existing
// device MQTT session. Use this when telemetry is already using MQTT, because
// ThingsBoard RPC delivery is tied to the active device session.
func StartDeviceListenerOnClient(ctx context.Context, client mqtt.Client, deviceName string, logger *slog.Logger) (*DeviceListener, error) {
	if logger == nil {
		logger = slog.Default()
	}
	if client == nil || !client.IsConnected() {
		return nil, fmt.Errorf("shared MQTT client is not connected")
	}

	listener := &DeviceListener{client: client}
	if err := listener.subscribe(deviceName, logger); err != nil {
		return nil, err
	}

	go func() {
		<-ctx.Done()
		listener.Close()
	}()

	return listener, nil
}

func (l *DeviceListener) subscribe(deviceName string, logger *slog.Logger) error {
	handler := func(client mqtt.Client, msg mqtt.Message) {
		handleDeviceRPCMessage(client, msg, deviceName, logger)
	}
	for _, topic := range []string{DeviceRPCRequestTopic, ShortRPCRequestTopic} {
		if tok := l.client.Subscribe(topic, 0, handler); tok.Wait() && tok.Error() != nil {
			return fmt.Errorf("subscribe %s: %w", topic, tok.Error())
		}
	}
	return nil
}

// Close disconnects the RPC MQTT client.
func (l *DeviceListener) Close() {
	if l == nil || l.client == nil || !l.disconnectOnClose || !l.client.IsConnected() {
		return
	}
	l.client.Disconnect(250)
}

func handleDeviceRPCMessage(client mqtt.Client, msg mqtt.Message, deviceName string, logger *slog.Logger) {
	requestID, responseTopic, ok := rpcRoute(msg.Topic())
	if !ok {
		logger.Warn("ignored RPC message on unexpected topic", "topic", msg.Topic())
		return
	}

	var cmd DeviceCommand
	if err := json.Unmarshal(msg.Payload(), &cmd); err != nil {
		logger.Error("decode RPC command", "request_id", requestID, "error", err)
		publishRPCResponse(client, requestID, responseTopic, map[string]string{"error": "invalid JSON"}, logger)
		return
	}
	cmd.Method = strings.TrimSpace(cmd.Method)
	if cmd.Method == "" {
		logger.Error("RPC command missing method", "request_id", requestID)
		publishRPCResponse(client, requestID, responseTopic, map[string]string{"error": "missing method"}, logger)
		return
	}

	logger.Info("received RPC command",
		"request_id", requestID,
		"method", cmd.Method,
		"params", string(cmd.Params),
	)

	response, err := ExecuteDeviceCommand(cmd, deviceName, logger)
	if err != nil {
		logger.Error("execute RPC command", "request_id", requestID, "method", cmd.Method, "error", err)
		response = map[string]string{"error": err.Error()}
	}
	publishRPCResponse(client, requestID, responseTopic, response, logger)
}

func rpcRoute(topic string) (requestID string, responseTopic string, ok bool) {
	switch {
	case strings.HasPrefix(topic, deviceRPCRequestPrefix):
		requestID = strings.TrimSpace(strings.TrimPrefix(topic, deviceRPCRequestPrefix))
		return requestID, deviceRPCResponseBase + requestID, requestID != ""
	case strings.HasPrefix(topic, shortRPCRequestPrefix):
		requestID = strings.TrimSpace(strings.TrimPrefix(topic, shortRPCRequestPrefix))
		return requestID, shortRPCResponseBase + requestID, requestID != ""
	default:
		return "", "", false
	}
}

func publishRPCResponse(client mqtt.Client, requestID string, topic string, response any, logger *slog.Logger) {
	payload, err := json.Marshal(response)
	if err != nil {
		logger.Error("marshal RPC response", "request_id", requestID, "error", err)
		return
	}

	if tok := client.Publish(topic, 0, false, payload); tok.Wait() && tok.Error() != nil {
		logger.Error("publish RPC response", "request_id", requestID, "topic", topic, "error", tok.Error())
		return
	}
	logger.Info("published RPC response", "request_id", requestID, "response", string(payload))
}

// ExecuteDeviceCommand maps lab RPC method names to virtual device behavior.
// The logger stands in for real hardware: actions a physical device would
// perform (GPIO, relay...) are logged to the device terminal instead.
func ExecuteDeviceCommand(cmd DeviceCommand, deviceName string, logger *slog.Logger) (any, error) {
	if logger == nil {
		logger = slog.Default()
	}
	switch strings.TrimSpace(cmd.Method) {
	case "sayHelloWorld":
		return SayHelloWorld(deviceName), nil
	case "setLight":
		return setLight(cmd.Params, logger)
	default:
		return nil, fmt.Errorf("unknown RPC method %q", cmd.Method)
	}
}

// SayHelloWorld is the Lab 2 two-way RPC action: the server receives this
// greeting, signed with the device name, as the RPC response.
func SayHelloWorld(deviceName string) string {
	deviceName = strings.TrimSpace(deviceName)
	if deviceName == "" {
		return "hello world"
	}
	return "hello world from " + deviceName
}

// setLight is the Lab 2 one-way RPC action: ThingsBoard delivers
// {"method": "setLight", "params": true}; the virtual device logs the new
// light state where a real device would drive a pin.
func setLight(params json.RawMessage, logger *slog.Logger) (any, error) {
	var on bool
	if err := json.Unmarshal(params, &on); err != nil {
		return nil, fmt.Errorf("setLight params must be true or false, got %s", string(params))
	}
	state := "off"
	if on {
		state = "on"
	}
	logger.Info("virtual light switched", "state", state)
	return map[string]string{"light": state}, nil
}
