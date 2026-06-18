package internal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

// Persistent flag names, shared across the command tree.
const (
	ProfileFlag = "profile"
	OutputFlag  = "output"
	LedgerFlag  = "ledger"
	NoColorFlag = "no-color"
)

// Profile is one named environment (sandbox, production, …).
type Profile struct {
	APIURL string `json:"api_url"`
	APIKey string `json:"api_key"`
}

// Config is the on-disk shape of ~/.corren/config.json.
type Config struct {
	Profiles      map[string]Profile `json:"profiles"`
	ActiveProfile string             `json:"active_profile"`
}

// ConfigDir returns the corren config directory (~/.corren), overridable with
// CORREN_CONFIG_DIR (handy for tests).
func ConfigDir() (string, error) {
	if d := os.Getenv("CORREN_CONFIG_DIR"); d != "" {
		return d, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".corren"), nil
}

func configPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// LoadConfig reads the config file, returning an empty (sandbox-default) config
// when it does not exist yet.
func LoadConfig() (*Config, error) {
	path, err := configPath()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return &Config{Profiles: map[string]Profile{}, ActiveProfile: "sandbox"}, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("invalid config %s: %w", path, err)
	}
	if c.Profiles == nil {
		c.Profiles = map[string]Profile{}
	}
	if c.ActiveProfile == "" {
		c.ActiveProfile = "sandbox"
	}
	return &c, nil
}

// SaveConfig writes the config file (0600, dir 0700).
func SaveConfig(c *Config) error {
	dir, err := ConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	path := filepath.Join(dir, "config.json")
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(b, '\n'), 0o600)
}

// ActiveProfileName resolves which profile to use: --profile flag wins, then the
// config's active_profile, then "sandbox".
func ActiveProfileName(cmd *cobra.Command, c *Config) string {
	if p, _ := cmd.Flags().GetString(ProfileFlag); p != "" {
		return p
	}
	if c.ActiveProfile != "" {
		return c.ActiveProfile
	}
	return "sandbox"
}
