package transport

import (
	"bytes"
	"fmt"
	"net/http"
	"time"
)

// HTTP sends telemetry by POSTing JSON to the ThingsBoard device REST
// endpoint: POST {base}/api/v1/{ACCESS_TOKEN}/telemetry.
type HTTP struct {
	url    string
	client *http.Client
}

// NewHTTP builds an HTTP sender; no connection is held between sends.
func NewHTTP(baseURL, accessToken string) *HTTP {
	return &HTTP{
		url:    fmt.Sprintf("%s/api/v1/%s/telemetry", baseURL, accessToken),
		client: &http.Client{Timeout: 10 * time.Second},
	}
}

func (h *HTTP) Name() string { return "http" }

// Send POSTs one JSON payload to the telemetry endpoint.
func (h *HTTP) Send(payload []byte) error {
	resp, err := h.client.Post(h.url, "application/json", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("post telemetry: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("post telemetry: unexpected status %s", resp.Status)
	}
	return nil
}

func (h *HTTP) Close() {}
