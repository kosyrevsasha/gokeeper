// Package localcfg manages the GoKeeper client local configuration file
// (config.json), including server URL, access/refresh tokens, and user ID.
package localcfg

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

// Config stores the GoKeeper client's local configuration, including
// server URL and current access/refresh tokens.
type Config struct {
	Version      int    `json:"version"`
	ServerURL    string `json:"server_url"`
	AccessToken  string `json:"access_token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	UserID       string `json:"user_id,omitempty"`
}

func defaultConfig() *Config {
	return &Config{Version: 1, ServerURL: "http://localhost:8080"}
}

func configDir() (string, error) {
	if runtime.GOOS == "windows" {
		base := os.Getenv("APPDATA")
		if base == "" {
			return "", errors.New("APPDATA not set")
		}
		return filepath.Join(base, "gokeeper"), nil
	}
	if runtime.GOOS == "darwin" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, "Library", "Application Support", "gokeeper"), nil
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "gokeeper"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "gokeeper"), nil
}

func path() (string, error) {
	dir, err := configDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads the configuration from config.json, creating a default
// config if the file does not exist.
func Load() (*Config, error) {
	p, err := path()
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			cfg := defaultConfig()
			_ = Save(cfg)
			return cfg, nil
		}
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, err
	}
	if cfg.ServerURL == "" {
		cfg.ServerURL = "http://localhost:8080"
	}
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	return &cfg, nil
}

// Save writes the configuration to config.json with secure file permissions.
func Save(cfg *Config) error {
	p, err := path()
	if err != nil {
		return err
	}
	_ = os.MkdirAll(filepath.Dir(p), 0o700)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0o600)
}

// SetTokens updates the configuration with new access/refresh tokens and
// user ID without writing to disk.
func SetTokens(cfg *Config, access, refresh, userID string) {
	cfg.AccessToken = access
	cfg.RefreshToken = refresh
	if userID != "" {
		cfg.UserID = userID
	}
}
