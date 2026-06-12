// Package thingsboard wraps the REST calls needed by the Lab 2 server CLI.
package thingsboard

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	RPCModeOneWay = "oneway"
	RPCModeTwoWay = "twoway"
)

// Client is a small ThingsBoard REST client.
type Client struct {
	baseURL string
	http    *http.Client
	jwt     string
}

// Device is the subset of a ThingsBoard device DTO needed by the CLI.
type Device struct {
	ID   string
	Name string
	Type string
}

// RPCRequest is the JSON body accepted by ThingsBoard's server-side RPC API.
type RPCRequest struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

// NewClient creates a REST client for a ThingsBoard base URL.
func NewClient(baseURL string, httpClient *http.Client) (*Client, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("ThingsBoard base URL cannot be empty")
	}
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{baseURL: baseURL, http: httpClient}, nil
}

// Login authenticates with username/password and stores the returned JWT.
func (c *Client) Login(ctx context.Context, username, password string) error {
	username = strings.TrimSpace(username)
	if username == "" {
		return fmt.Errorf("username cannot be empty")
	}
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}

	body := map[string]string{
		"username": username,
		"password": password,
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := c.doJSON(ctx, http.MethodPost, "/api/auth/login", body, false, &out); err != nil {
		return err
	}
	out.Token = strings.TrimSpace(out.Token)
	if out.Token == "" {
		return fmt.Errorf("login response did not include token")
	}
	c.jwt = out.Token
	return nil
}

// ListTenantDevices returns the first page of devices visible to the tenant user.
func (c *Client) ListTenantDevices(ctx context.Context, pageSize int) ([]Device, error) {
	if pageSize <= 0 {
		pageSize = 100
	}

	path := fmt.Sprintf("/api/tenant/devices?pageSize=%d&page=0", pageSize)
	var out struct {
		Data []struct {
			ID struct {
				ID string `json:"id"`
			} `json:"id"`
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"data"`
	}
	if err := c.doJSON(ctx, http.MethodGet, path, nil, true, &out); err != nil {
		return nil, err
	}

	devices := make([]Device, 0, len(out.Data))
	for _, item := range out.Data {
		if strings.TrimSpace(item.ID.ID) == "" {
			continue
		}
		devices = append(devices, Device{
			ID:   item.ID.ID,
			Name: item.Name,
			Type: item.Type,
		})
	}
	return devices, nil
}

// SendRPC sends a server-side RPC request to one device.
func (c *Client) SendRPC(ctx context.Context, mode string, deviceID string, rpc RPCRequest) ([]byte, error) {
	mode = strings.TrimSpace(mode)
	if mode != RPCModeOneWay && mode != RPCModeTwoWay {
		return nil, fmt.Errorf("invalid RPC mode %q", mode)
	}
	deviceID = strings.TrimSpace(deviceID)
	if deviceID == "" {
		return nil, fmt.Errorf("device ID cannot be empty")
	}
	rpc.Method = strings.TrimSpace(rpc.Method)
	if rpc.Method == "" {
		return nil, fmt.Errorf("RPC method cannot be empty")
	}
	if len(bytes.TrimSpace(rpc.Params)) == 0 {
		rpc.Params = json.RawMessage(`{}`)
	}
	if !json.Valid(rpc.Params) {
		return nil, fmt.Errorf("RPC params must be valid JSON")
	}

	path := fmt.Sprintf("/api/rpc/%s/%s", mode, url.PathEscape(deviceID))
	raw, err := json.Marshal(rpc)
	if err != nil {
		return nil, fmt.Errorf("encode RPC request: %w", err)
	}
	return c.doRaw(ctx, http.MethodPost, path, raw, true)
}

func (c *Client) doJSON(ctx context.Context, method string, path string, body any, auth bool, out any) error {
	var payload []byte
	var err error
	if body != nil {
		payload, err = json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode request body: %w", err)
		}
	}

	raw, err := c.doRaw(ctx, method, path, payload, auth)
	if err != nil {
		return err
	}
	if out == nil || len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

func (c *Client) doRaw(ctx context.Context, method string, path string, body []byte, auth bool) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if auth {
		if strings.TrimSpace(c.jwt) == "" {
			return nil, fmt.Errorf("not authenticated")
		}
		req.Header.Set("X-Authorization", "Bearer "+c.jwt)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read response body: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		message := strings.TrimSpace(string(raw))
		if message == "" {
			message = resp.Status
		}
		return nil, fmt.Errorf("%s %s failed: %s", method, path, message)
	}
	return raw, nil
}
