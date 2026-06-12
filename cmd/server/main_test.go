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
		"-method", "doHello",
		"-params", `{"name":"huynh"}`,
	})
	if err != nil {
		t.Fatalf("parseCLI() error = %v", err)
	}
	if opts.deviceID != "device-1" || opts.mode != thingsboard.RPCModeTwoWay || opts.method != "doHello" {
		t.Fatalf("opts = %#v", opts)
	}
}

func TestChooseRPCSkipsDeviceListWhenDeviceIDProvided(t *testing.T) {
	choice, err := chooseRPC(context.Background(), nil, cliOptions{
		deviceID: "device-1",
		mode:     thingsboard.RPCModeTwoWay,
		method:   "doHello",
		params:   "",
	})
	if err != nil {
		t.Fatalf("chooseRPC() error = %v", err)
	}
	if choice.device.ID != "device-1" || choice.mode != thingsboard.RPCModeTwoWay || choice.method != "doHello" {
		t.Fatalf("choice = %#v", choice)
	}
	if string(choice.params) != "{}" {
		t.Fatalf("params = %s, want {}", choice.params)
	}
}
