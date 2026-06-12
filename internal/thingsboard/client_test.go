package thingsboard

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientLoginListAndSendTwoWayRPC(t *testing.T) {
	var sawLogin bool
	var sawList bool
	var sawRPC bool

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/auth/login":
			sawLogin = true
			if r.Method != http.MethodPost {
				t.Fatalf("login method = %s, want POST", r.Method)
			}
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode login body: %v", err)
			}
			if body["username"] != "user@example.com" || body["password"] != "secret" {
				t.Fatalf("login body = %#v", body)
			}
			_, _ = w.Write([]byte(`{"token":"jwt-token"}`))
		case "/api/tenant/devices":
			sawList = true
			if r.Method != http.MethodGet {
				t.Fatalf("list method = %s, want GET", r.Method)
			}
			if got := r.Header.Get("X-Authorization"); got != "Bearer jwt-token" {
				t.Fatalf("auth header = %q, want bearer token", got)
			}
			if got := r.URL.Query().Get("pageSize"); got != "50" {
				t.Fatalf("pageSize = %q, want 50", got)
			}
			_, _ = w.Write([]byte(`{"data":[{"id":{"id":"device-1"},"name":"lab-client-01","type":"default"}]}`))
		case "/api/rpc/twoway/device-1":
			sawRPC = true
			if r.Method != http.MethodPost {
				t.Fatalf("RPC method = %s, want POST", r.Method)
			}
			if got := r.Header.Get("X-Authorization"); got != "Bearer jwt-token" {
				t.Fatalf("auth header = %q, want bearer token", got)
			}
			var body RPCRequest
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode RPC body: %v", err)
			}
			if body.Method != "doHello" || string(body.Params) != "{}" {
				t.Fatalf("RPC body = %#v", body)
			}
			_, _ = w.Write([]byte(`"hello world"`))
		default:
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
	}))
	defer server.Close()

	client, err := NewClient(server.URL, server.Client())
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if err := client.Login(context.Background(), "user@example.com", "secret"); err != nil {
		t.Fatalf("Login() error = %v", err)
	}

	devices, err := client.ListTenantDevices(context.Background(), 50)
	if err != nil {
		t.Fatalf("ListTenantDevices() error = %v", err)
	}
	if len(devices) != 1 || devices[0].ID != "device-1" || devices[0].Name != "lab-client-01" {
		t.Fatalf("devices = %#v", devices)
	}

	resp, err := client.SendRPC(context.Background(), RPCModeTwoWay, devices[0].ID, RPCRequest{
		Method: "doHello",
		Params: json.RawMessage(`{}`),
	})
	if err != nil {
		t.Fatalf("SendRPC() error = %v", err)
	}
	if string(resp) != `"hello world"` {
		t.Fatalf("RPC response = %s, want quoted hello world", resp)
	}

	if !sawLogin || !sawList || !sawRPC {
		t.Fatalf("sawLogin=%v sawList=%v sawRPC=%v", sawLogin, sawList, sawRPC)
	}
}

func TestSendRPCRejectsInvalidMode(t *testing.T) {
	client, err := NewClient("https://thingsboard.cloud", nil)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if _, err := client.SendRPC(context.Background(), "bad", "device-1", RPCRequest{Method: "doHello"}); err == nil {
		t.Fatal("SendRPC() error = nil, want invalid mode error")
	}
}
