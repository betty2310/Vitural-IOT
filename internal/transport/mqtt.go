package transport

import (
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// telemetryTopic is the fixed ThingsBoard topic a device publishes its own
// telemetry to.
const telemetryTopic = "v1/devices/me/telemetry"

// MQTT sends telemetry over a persistent MQTT connection, authenticating
// with the device access token as the username.
type MQTT struct {
	client mqtt.Client
}

// NewMQTT connects to the broker with the device's access token.
func NewMQTT(host, port, deviceName, accessToken string) (*MQTT, error) {
	opts := mqtt.NewClientOptions().
		AddBroker(fmt.Sprintf("tcp://%s:%s", host, port)).
		SetClientID("telemetry-" + deviceName).
		SetUsername(accessToken).
		SetConnectTimeout(10 * time.Second).
		SetAutoReconnect(true)

	client := mqtt.NewClient(opts)
	if tok := client.Connect(); tok.Wait() && tok.Error() != nil {
		return nil, fmt.Errorf("connect MQTT telemetry client: %w", tok.Error())
	}
	return &MQTT{client: client}, nil
}

// Client exposes the underlying MQTT connection for device features that must
// share the same ThingsBoard device session, such as server-side RPC.
func (m *MQTT) Client() mqtt.Client { return m.client }

func (m *MQTT) Name() string { return "mqtt" }

// Send publishes one JSON payload to the device telemetry topic.
func (m *MQTT) Send(payload []byte) error {
	if tok := m.client.Publish(telemetryTopic, 1, false, payload); tok.Wait() && tok.Error() != nil {
		return fmt.Errorf("publish %s: %w", telemetryTopic, tok.Error())
	}
	return nil
}

func (m *MQTT) Close() { m.client.Disconnect(250) }
