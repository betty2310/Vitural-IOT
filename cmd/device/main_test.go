package main

import "testing"

func TestParseCLIClientName(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "positional", args: []string{"lab-client-01"}, want: "lab-client-01"},
		{name: "flag", args: []string{"-client-name", "lab-client-02"}, want: "lab-client-02"},
		{name: "short flag", args: []string{"-client", "lab-client-03"}, want: "lab-client-03"},
		{name: "trim", args: []string{"  lab-client-04  "}, want: "lab-client-04"},
		{name: "no override", args: nil, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCLI(tt.args)
			if err != nil {
				t.Fatalf("parseCLI() error = %v", err)
			}
			if got.clientName != tt.want {
				t.Fatalf("parseCLI().clientName = %q, want %q", got.clientName, tt.want)
			}
		})
	}
}

func TestParseCLIRejectsDuplicateClientName(t *testing.T) {
	_, err := parseCLI([]string{"-client-name", "flag-client", "positional-client"})
	if err == nil {
		t.Fatal("parseCLI() error = nil, want duplicate client name error")
	}
}

func TestParseCLIRejectsEmptyClientName(t *testing.T) {
	tests := [][]string{
		{"   "},
		{"-client-name", "   "},
	}

	for _, args := range tests {
		if _, err := parseCLI(args); err == nil {
			t.Fatalf("parseCLI(%q) error = nil, want empty client name error", args)
		}
	}
}
