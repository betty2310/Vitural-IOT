package tokenstore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetMissingFileReturnsNoToken(t *testing.T) {
	store := New(filepath.Join(t.TempDir(), ".device-tokens.json"))

	token, ok, err := store.Get("client-a")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if ok {
		t.Fatalf("Get() ok = true, want false")
	}
	if token != "" {
		t.Fatalf("Get() token = %q, want empty", token)
	}
}

func TestPutAndGetTokenByClientName(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".device-tokens.json")
	store := New(path)

	if err := store.Put("client-a", "token-a"); err != nil {
		t.Fatalf("Put(client-a) error = %v", err)
	}
	if err := store.Put("client-b", "token-b"); err != nil {
		t.Fatalf("Put(client-b) error = %v", err)
	}

	token, ok, err := store.Get("client-a")
	if err != nil {
		t.Fatalf("Get(client-a) error = %v", err)
	}
	if !ok || token != "token-a" {
		t.Fatalf("Get(client-a) = %q, %v, want token-a, true", token, ok)
	}

	token, ok, err = store.Get("client-b")
	if err != nil {
		t.Fatalf("Get(client-b) error = %v", err)
	}
	if !ok || token != "token-b" {
		t.Fatalf("Get(client-b) = %q, %v, want token-b, true", token, ok)
	}
}

func TestPutWritesPrivateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".device-tokens.json")
	store := New(path)

	if err := store.Put("client-a", "token-a"); err != nil {
		t.Fatalf("Put() error = %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if got := info.Mode().Perm(); got != 0o600 {
		t.Fatalf("token store mode = %o, want 600", got)
	}
}
