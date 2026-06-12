package main

import (
	"context"
	"testing"

	"github.com/betty/iot-vit/internal/thingsboard"
)

func TestParseJSONDefaultsEmptyInput(t *testing.T) {
	got, err := parseJSON("  ")
	if err != nil {
		t.Fatalf("parseJSON() error = %v", err)
	}
	if string(got) != "{}" {
		t.Fatalf("parseJSON() = %s, want {}", got)
	}
}

func TestValidateJSONAllowsEmptyInput(t *testing.T) {
	if err := validateJSON(""); err != nil {
		t.Fatalf("validateJSON(empty) error = %v", err)
	}
}

func TestParseJSONRejectsInvalidJSON(t *testing.T) {
	if _, err := parseJSON("{bad"); err == nil {
		t.Fatal("parseJSON() error = nil, want invalid JSON error")
	}
}

func TestParseCLIRejectsPositionalArgs(t *testing.T) {
	if _, err := parseCLI([]string{"extra"}); err == nil {
		t.Fatal("parseCLI() error = nil, want usage error")
	}
}

func TestParseCLIAcceptsNonInteractiveRPCFlags(t *testing.T) {
	opts, err := parseCLI([]string{
		"-device-id", "device-1",
		"-mode", "twoway",
		"-method", "sayHelloWorld",
		"-params", `{"name":"huynh"}`,
	})
	if err != nil {
		t.Fatalf("parseCLI() error = %v", err)
	}
	if opts.deviceID != "device-1" || opts.mode != thingsboard.RPCModeTwoWay || opts.method != "sayHelloWorld" {
		t.Fatalf("opts = %#v", opts)
	}
}

func TestResolveRPCInputsDefaultsByMode(t *testing.T) {
	tests := []struct {
		mode, method, params string
		wantMethod           string
		wantParams           string
	}{
		{mode: thingsboard.RPCModeTwoWay, wantMethod: "sayHelloWorld", wantParams: ""},
		{mode: thingsboard.RPCModeOneWay, wantMethod: "setLight", wantParams: "true"},
		{mode: thingsboard.RPCModeOneWay, params: "false", wantMethod: "setLight", wantParams: "false"},
		{mode: thingsboard.RPCModeTwoWay, method: "setLight", wantMethod: "setLight", wantParams: "true"},
		{mode: thingsboard.RPCModeOneWay, method: "doReboot", wantMethod: "doReboot", wantParams: ""},
	}
	for _, tt := range tests {
		method, params := resolveRPCInputs(tt.mode, tt.method, tt.params)
		if method != tt.wantMethod || params != tt.wantParams {
			t.Fatalf("resolveRPCInputs(%q, %q, %q) = %q, %q, want %q, %q",
				tt.mode, tt.method, tt.params, method, params, tt.wantMethod, tt.wantParams)
		}
	}
}

func TestChooseRPCSkipsDeviceListWhenDeviceIDProvided(t *testing.T) {
	choice, err := chooseRPC(context.Background(), nil, cliOptions{
		deviceID: "device-1",
		mode:     thingsboard.RPCModeTwoWay,
		method:   "",
		params:   "",
	})
	if err != nil {
		t.Fatalf("chooseRPC() error = %v", err)
	}
	if choice.device.ID != "device-1" || choice.mode != thingsboard.RPCModeTwoWay || choice.method != "sayHelloWorld" {
		t.Fatalf("choice = %#v", choice)
	}
	if string(choice.params) != "{}" {
		t.Fatalf("params = %s, want {}", choice.params)
	}
}

func TestChooseRPCOneWayDefaultsToSetLight(t *testing.T) {
	choice, err := chooseRPC(context.Background(), nil, cliOptions{
		deviceID: "device-1",
		mode:     thingsboard.RPCModeOneWay,
	})
	if err != nil {
		t.Fatalf("chooseRPC() error = %v", err)
	}
	if choice.method != "setLight" || string(choice.params) != "true" {
		t.Fatalf("choice = %#v, want setLight with params true", choice)
	}
}
