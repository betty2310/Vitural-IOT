package tbrpc

import (
	"encoding/json"
	"io"
	"log/slog"
	"reflect"
	"testing"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestExecuteDeviceCommandSayHelloWorld(t *testing.T) {
	got, err := ExecuteDeviceCommand(DeviceCommand{
		Method: "sayHelloWorld",
		Params: json.RawMessage(`{}`),
	}, "my-device-01", discardLogger())
	if err != nil {
		t.Fatalf("ExecuteDeviceCommand() error = %v", err)
	}
	if got != "hello world from my-device-01" {
		t.Fatalf("ExecuteDeviceCommand() = %q, want hello world from my-device-01", got)
	}
}

func TestSayHelloWorldWithoutDeviceName(t *testing.T) {
	if got := SayHelloWorld("  "); got != "hello world" {
		t.Fatalf("SayHelloWorld(blank) = %q, want hello world", got)
	}
}

func TestExecuteDeviceCommandSetLight(t *testing.T) {
	tests := []struct {
		params string
		want   map[string]string
	}{
		{params: `true`, want: map[string]string{"light": "on"}},
		{params: `false`, want: map[string]string{"light": "off"}},
	}
	for _, tt := range tests {
		got, err := ExecuteDeviceCommand(DeviceCommand{
			Method: "setLight",
			Params: json.RawMessage(tt.params),
		}, "my-device-01", discardLogger())
		if err != nil {
			t.Fatalf("ExecuteDeviceCommand(setLight %s) error = %v", tt.params, err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Fatalf("ExecuteDeviceCommand(setLight %s) = %v, want %v", tt.params, got, tt.want)
		}
	}
}

func TestExecuteDeviceCommandSetLightRejectsBadParams(t *testing.T) {
	for _, params := range []string{`"yes"`, `{}`, ``} {
		_, err := ExecuteDeviceCommand(DeviceCommand{
			Method: "setLight",
			Params: json.RawMessage(params),
		}, "my-device-01", discardLogger())
		if err == nil {
			t.Fatalf("ExecuteDeviceCommand(setLight %s) error = nil, want bad params error", params)
		}
	}
}

func TestExecuteDeviceCommandRejectsUnknownMethod(t *testing.T) {
	_, err := ExecuteDeviceCommand(DeviceCommand{Method: "doReboot"}, "my-device-01", discardLogger())
	if err == nil {
		t.Fatal("ExecuteDeviceCommand() error = nil, want unknown method error")
	}
}

func TestRPCRequestID(t *testing.T) {
	got, responseTopic, ok := rpcRoute("v1/devices/me/rpc/request/5")
	if !ok || got != "5" || responseTopic != "v1/devices/me/rpc/response/5" {
		t.Fatalf("rpcRoute() = %q, %q, %v", got, responseTopic, ok)
	}

	got, responseTopic, ok = rpcRoute("v2/r/req/7")
	if !ok || got != "7" || responseTopic != "v2/r/res/7" {
		t.Fatalf("rpcRoute(short) = %q, %q, %v", got, responseTopic, ok)
	}

	if got, responseTopic, ok := rpcRoute("v1/devices/me/rpc/response/5"); ok || got != "" || responseTopic != "" {
		t.Fatalf("rpcRoute(response topic) = %q, %q, %v, want empty, empty, false", got, responseTopic, ok)
	}
}
