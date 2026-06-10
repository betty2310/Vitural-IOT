// Package provision implements ThingsBoard device provisioning over MQTT
// (Lab 1 · Bài tập 1): the device registers itself and receives an ACCESS_TOKEN.
package provision

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

const (
	// provisionUsername is the fixed MQTT username ThingsBoard reserves for
	// devices that do not have credentials yet.
	provisionUsername = "provision"

	requestTopic  = "/provision/request"
	responseTopic = "/provision/response"
)

type request struct {
	DeviceName            string `json:"deviceName"`
	ProvisionDeviceKey    string `json:"provisionDeviceKey"`
	ProvisionDeviceSecret string `json:"provisionDeviceSecret"`
}

type response struct {
	Status           string `json:"status"`
	CredentialsType  string `json:"credentialsType"`
	CredentialsValue string `json:"credentialsValue"`
	ErrorMsg         string `json:"errorMsg"`
}

// ViaMQTT connects to the broker as the special "provision" user, publishes a
// provisioning request and waits for the response carrying the access token.
func ViaMQTT(ctx context.Context, host, port, deviceName, key, secret string) (string, error) {
	opts := mqtt.NewClientOptions().
		AddBroker(fmt.Sprintf("tcp://%s:%s", host, port)).
		SetClientID("provision-" + deviceName).
		SetUsername(provisionUsername).
		SetConnectTimeout(10 * time.Second)

	client := mqtt.NewClient(opts)
	if tok := client.Connect(); tok.Wait() && tok.Error() != nil {
		return "", fmt.Errorf("connect for provisioning: %w", tok.Error())
	}
	defer client.Disconnect(250)

	respCh := make(chan response, 1)
	if tok := client.Subscribe(responseTopic, 1, func(_ mqtt.Client, msg mqtt.Message) {
		var resp response
		if err := json.Unmarshal(msg.Payload(), &resp); err != nil {
			return
		}
		select {
		case respCh <- resp:
		default:
		}
	}); tok.Wait() && tok.Error() != nil {
		return "", fmt.Errorf("subscribe %s: %w", responseTopic, tok.Error())
	}

	payload, err := json.Marshal(request{
		DeviceName:            deviceName,
		ProvisionDeviceKey:    key,
		ProvisionDeviceSecret: secret,
	})
	if err != nil {
		return "", fmt.Errorf("marshal provision request: %w", err)
	}
	if tok := client.Publish(requestTopic, 1, false, payload); tok.Wait() && tok.Error() != nil {
		return "", fmt.Errorf("publish %s: %w", requestTopic, tok.Error())
	}

	select {
	case resp := <-respCh:
		fmt.Printf("response: %s", resp.Status)
		if resp.Status != "SUCCESS" {
			return "", fmt.Errorf("provisioning failed: status=%s error=%s", resp.Status, resp.ErrorMsg)
		}
		return resp.CredentialsValue, nil
	case <-time.After(15 * time.Second):
		return "", fmt.Errorf("provisioning timed out waiting on %s", responseTopic)
	case <-ctx.Done():
		return "", ctx.Err()
	}
}
