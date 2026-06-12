// Command server is the Lab 2 operator CLI: it logs into ThingsBoard over REST,
// lists tenant devices, and sends server-side RPC commands to one device.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/AlecAivazis/survey/v2"
	"github.com/betty/iot-vit/internal/thingsboard"
	"github.com/joho/godotenv"
)

const (
	envFile             = ".env"
	defaultBaseURL      = "https://thingsboard.cloud"
	defaultOneWayMethod = "setLight"
	defaultTwoWayMethod = "sayHelloWorld"
	defaultOneWayParams = "true"
	emptyRPCParams      = "{}"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(os.Args[1:]); err != nil {
		logger.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

type cliOptions struct {
	baseURL  string
	username string
	password string
	pageSize int
	deviceID string
	mode     string
	method   string
	params   string
}

type rpcChoice struct {
	device thingsboard.Device
	mode   string
	method string
	params json.RawMessage
}

func parseCLI(args []string) (cliOptions, error) {
	flags := flag.NewFlagSet("server", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	var opts cliOptions
	flags.StringVar(&opts.baseURL, "base-url", "", "ThingsBoard HTTP base URL")
	flags.StringVar(&opts.username, "username", "", "ThingsBoard username")
	flags.StringVar(&opts.password, "password", "", "ThingsBoard password")
	flags.IntVar(&opts.pageSize, "page-size", 100, "maximum number of tenant devices to list")
	flags.StringVar(&opts.deviceID, "device-id", "", "send without the interactive device selector")
	flags.StringVar(&opts.mode, "mode", thingsboard.RPCModeTwoWay, "RPC mode: twoway or oneway")
	flags.StringVar(&opts.method, "method", "", "RPC method to send (default: sayHelloWorld for twoway, setLight for oneway)")
	flags.StringVar(&opts.params, "params", "", "RPC params as JSON; empty sends {}")

	if err := flags.Parse(args); err != nil {
		return cliOptions{}, err
	}
	if len(flags.Args()) > 0 {
		return cliOptions{}, fmt.Errorf("usage: server [-base-url url] [-username email] [-password password] [-page-size n]")
	}
	if opts.pageSize <= 0 {
		return cliOptions{}, fmt.Errorf("page size must be positive")
	}
	if opts.mode != thingsboard.RPCModeOneWay && opts.mode != thingsboard.RPCModeTwoWay {
		return cliOptions{}, fmt.Errorf("mode must be %q or %q", thingsboard.RPCModeTwoWay, thingsboard.RPCModeOneWay)
	}
	if _, err := parseJSON(opts.params); err != nil {
		return cliOptions{}, fmt.Errorf("params: %w", err)
	}
	return opts, nil
}

func run(args []string) error {
	opts, err := parseCLI(args)
	if err != nil {
		return err
	}

	_ = godotenv.Load(envFile)
	cfg := mergeEnv(opts)
	if err := promptCredentials(&cfg); err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	client, err := thingsboard.NewClient(cfg.baseURL, nil)
	if err != nil {
		return err
	}
	if err := client.Login(ctx, cfg.username, cfg.password); err != nil {
		return err
	}

	choice, err := chooseRPC(ctx, client, cfg)
	if err != nil {
		return err
	}

	response, err := client.SendRPC(ctx, choice.mode, choice.device.ID, thingsboard.RPCRequest{
		Method: choice.method,
		Params: choice.params,
	})
	if err != nil {
		return err
	}

	fmt.Printf("sent %s RPC %q to %s (%s)\n", choice.mode, choice.method, choice.device.Name, choice.device.ID)
	if choice.mode == thingsboard.RPCModeTwoWay {
		if len(bytes.TrimSpace(response)) == 0 {
			fmt.Println("response: <empty>")
		} else {
			fmt.Printf("response: %s\n", bytes.TrimSpace(response))
		}
	}
	return nil
}

// resolveRPCInputs fills the mode-dependent defaults: setLight for one-way,
// sayHelloWorld for two-way, and params "true" when setLight gets no params.
func resolveRPCInputs(mode, method, params string) (string, string) {
	method = strings.TrimSpace(method)
	if method == "" {
		if mode == thingsboard.RPCModeOneWay {
			method = defaultOneWayMethod
		} else {
			method = defaultTwoWayMethod
		}
	}
	if strings.TrimSpace(params) == "" && method == defaultOneWayMethod {
		params = defaultOneWayParams
	}
	return method, params
}

func chooseRPC(ctx context.Context, client *thingsboard.Client, cfg cliOptions) (rpcChoice, error) {
	if strings.TrimSpace(cfg.deviceID) != "" {
		method, paramsText := resolveRPCInputs(cfg.mode, cfg.method, cfg.params)
		params, err := parseJSON(paramsText)
		if err != nil {
			return rpcChoice{}, err
		}
		return rpcChoice{
			device: thingsboard.Device{
				ID:   strings.TrimSpace(cfg.deviceID),
				Name: strings.TrimSpace(cfg.deviceID),
			},
			mode:   cfg.mode,
			method: method,
			params: params,
		}, nil
	}

	devices, err := client.ListTenantDevices(ctx, cfg.pageSize)
	if err != nil {
		return rpcChoice{}, err
	}
	if len(devices) == 0 {
		return rpcChoice{}, fmt.Errorf("no devices returned by ThingsBoard")
	}
	return promptRPCChoice(devices)
}

func mergeEnv(opts cliOptions) cliOptions {
	if opts.baseURL == "" {
		opts.baseURL = getenv("TB_HTTP_BASE_URL", defaultBaseURL)
	}
	opts.baseURL = strings.TrimRight(strings.TrimSpace(opts.baseURL), "/")

	if opts.username == "" {
		opts.username = os.Getenv("TB_USERNAME")
	}
	if opts.password == "" {
		opts.password = os.Getenv("TB_PASSWORD")
	}
	return opts
}

func promptCredentials(cfg *cliOptions) error {
	if strings.TrimSpace(cfg.baseURL) == "" {
		cfg.baseURL = defaultBaseURL
	}
	if strings.TrimSpace(cfg.username) == "" {
		if err := survey.AskOne(&survey.Input{
			Message: "ThingsBoard username:",
		}, &cfg.username, survey.WithValidator(survey.Required)); err != nil {
			return err
		}
	}
	if cfg.password == "" {
		if err := survey.AskOne(&survey.Password{
			Message: "ThingsBoard password:",
		}, &cfg.password, survey.WithValidator(survey.Required)); err != nil {
			return err
		}
	}
	return nil
}

func promptRPCChoice(devices []thingsboard.Device) (rpcChoice, error) {
	labels := make([]string, 0, len(devices))
	byLabel := make(map[string]thingsboard.Device, len(devices))
	for _, device := range devices {
		label := deviceLabel(device)
		labels = append(labels, label)
		byLabel[label] = device
	}

	var selectedLabel string
	if err := survey.AskOne(&survey.Select{
		Message: "Select device:",
		Options: labels,
	}, &selectedLabel, survey.WithValidator(survey.Required)); err != nil {
		return rpcChoice{}, err
	}

	mode := thingsboard.RPCModeTwoWay
	if err := survey.AskOne(&survey.Select{
		Message: "RPC mode:",
		Options: []string{thingsboard.RPCModeTwoWay, thingsboard.RPCModeOneWay},
		Default: thingsboard.RPCModeTwoWay,
	}, &mode, survey.WithValidator(survey.Required)); err != nil {
		return rpcChoice{}, err
	}

	defaultMethod, _ := resolveRPCInputs(mode, "", "")
	method := defaultMethod
	if err := survey.AskOne(&survey.Input{
		Message: "RPC method:",
		Default: defaultMethod,
	}, &method, survey.WithValidator(survey.Required)); err != nil {
		return rpcChoice{}, err
	}

	method, defaultParams := resolveRPCInputs(mode, method, "")
	paramsText := defaultParams
	if err := survey.AskOne(&survey.Input{
		Message: "RPC params JSON:",
		Default: defaultParams,
	}, &paramsText, survey.WithValidator(validateJSON)); err != nil {
		return rpcChoice{}, err
	}
	params, err := parseJSON(paramsText)
	if err != nil {
		return rpcChoice{}, err
	}

	return rpcChoice{
		device: byLabel[selectedLabel],
		mode:   mode,
		method: method,
		params: params,
	}, nil
}

func deviceLabel(device thingsboard.Device) string {
	if strings.TrimSpace(device.Type) == "" {
		return fmt.Sprintf("%s (%s)", device.Name, device.ID)
	}
	return fmt.Sprintf("%s [%s] (%s)", device.Name, device.Type, device.ID)
}

func validateJSON(answer any) error {
	_, err := parseJSON(fmt.Sprint(answer))
	return err
}

func parseJSON(input string) (json.RawMessage, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		input = emptyRPCParams
	}
	raw := json.RawMessage(input)
	if !json.Valid(raw) {
		return nil, fmt.Errorf("must be valid JSON")
	}
	return raw, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
