package tbrpc

import (
	"encoding/json"
	"testing"
)

func TestExecuteDeviceCommandDoHello(t *testing.T) {
	got, err := ExecuteDeviceCommand(DeviceCommand{
		Method: "doHello",
		Params: json.RawMessage(`{}`),
	})
	if err != nil {
		t.Fatalf("ExecuteDeviceCommand() error = %v", err)
	}
	if got != "hello world" {
		t.Fatalf("ExecuteDeviceCommand() = %q, want hello world", got)
	}
}

func TestExecuteDeviceCommandRejectsUnknownMethod(t *testing.T) {
	_, err := ExecuteDeviceCommand(DeviceCommand{Method: "setLight"})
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
