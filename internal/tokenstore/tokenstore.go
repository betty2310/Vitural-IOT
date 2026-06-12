// Package tokenstore persists ThingsBoard device access tokens by client name.
package tokenstore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Store is a small JSON-backed token store.
type Store struct {
	path string
}

// New returns a token store backed by path.
func New(path string) *Store {
	return &Store{path: path}
}

// Get returns the access token for clientName when one has been stored.
func (s *Store) Get(clientName string) (string, bool, error) {
	clientName = strings.TrimSpace(clientName)
	if clientName == "" {
		return "", false, nil
	}

	tokens, err := s.load()
	if err != nil {
		return "", false, err
	}

	token := strings.TrimSpace(tokens[clientName])
	return token, token != "", nil
}

// Put stores token for clientName.
func (s *Store) Put(clientName, token string) error {
	clientName = strings.TrimSpace(clientName)
	token = strings.TrimSpace(token)
	if clientName == "" {
		return fmt.Errorf("client name cannot be empty")
	}
	if token == "" {
		return fmt.Errorf("access token cannot be empty")
	}

	tokens, err := s.load()
	if err != nil {
		return err
	}
	tokens[clientName] = token

	payload, err := json.MarshalIndent(tokens, "", "  ")
	if err != nil {
		return fmt.Errorf("encode token store %s: %w", s.path, err)
	}
	payload = append(payload, '\n')

	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return fmt.Errorf("create token store directory: %w", err)
	}
	if err := os.WriteFile(s.path, payload, 0o600); err != nil {
		return fmt.Errorf("write token store %s: %w", s.path, err)
	}
	if err := os.Chmod(s.path, 0o600); err != nil {
		return fmt.Errorf("set token store permissions %s: %w", s.path, err)
	}

	return nil
}

func (s *Store) load() (map[string]string, error) {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if os.IsNotExist(err) {
			return map[string]string{}, nil
		}
		return nil, fmt.Errorf("read token store %s: %w", s.path, err)
	}
	if strings.TrimSpace(string(raw)) == "" {
		return map[string]string{}, nil
	}

	var tokens map[string]string
	if err := json.Unmarshal(raw, &tokens); err != nil {
		return nil, fmt.Errorf("decode token store %s: %w", s.path, err)
	}
	if tokens == nil {
		return map[string]string{}, nil
	}

	return tokens, nil
}
