// Package localconfig reads and writes the agentgrid client's configuration
// file: the server, the client credential, and each local agent's runtime.
// Runtime commands and secrets stay in this file and never reach the server.
package localconfig

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// FileName is the configuration file inside the configuration directory.
const FileName = "config.json"

// Config is the client configuration.
type Config struct {
	Server     string  `json:"server"`
	ClientID   string  `json:"client_id"`
	Credential string  `json:"credential"`
	Username   string  `json:"username"`
	CAFile     string  `json:"ca_file,omitempty"`
	Agents     []Agent `json:"agents"`
}

// Agent is a local agent and how to run it.
type Agent struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description,omitempty"`
	Concurrency int     `json:"concurrency,omitempty"`
	Runtime     Runtime `json:"runtime"`
}

// Runtime selects and configures a runtime adapter.
type Runtime struct {
	// Type is "command" or "http".
	Type string `json:"type"`
	// Command is the argv of a command runtime; it is never run through a shell.
	Command []string `json:"command,omitempty"`
	// Input is "stdin" (default) or "arg", which replaces "{message}" in Command.
	Input string            `json:"input,omitempty"`
	Dir   string            `json:"dir,omitempty"`
	Env   map[string]string `json:"env,omitempty"`
	// URL is the endpoint of an http runtime.
	URL string `json:"url,omitempty"`
	// Preset records which detected CLI the runtime came from, for display.
	Preset string `json:"preset,omitempty"`
}

// Dir returns the configuration directory: $AGENTGRID_CONFIG_DIR, or
// "agentgrid" under the user's configuration directory.
func Dir() (string, error) {
	if d := os.Getenv("AGENTGRID_CONFIG_DIR"); d != "" {
		return d, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "agentgrid"), nil
}

// ErrNotConnected means no configuration file exists yet.
var ErrNotConnected = errors.New("not connected; run: agentgrid connect <server-url>")

// Load reads the configuration in dir.
func Load(dir string) (Config, error) {
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, ErrNotConnected
	}
	if err != nil {
		return Config{}, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", filepath.Join(dir, FileName), err)
	}
	return c, nil
}

// Save writes c to dir atomically, readable only by the current user since
// it holds the client credential.
func Save(dir string, c Config) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.json")
	if err != nil {
		return err
	}
	// After a successful rename the temporary name no longer exists, so the
	// removal fails harmlessly.
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close() // the chmod error is the one worth reporting
		return err
	}
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		_ = tmp.Close() // the write error is the one worth reporting
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), filepath.Join(dir, FileName))
}

// AgentByName returns the local agent with name or ID.
func (c Config) AgentByName(nameOrID string) (Agent, int, bool) {
	for i, a := range c.Agents {
		if a.Name == nameOrID || a.ID == nameOrID {
			return a, i, true
		}
	}
	return Agent{}, -1, false
}
