package appconfig

import (
	"encoding/json"
	"errors"
	"os"
)

type ServerConfig struct {
	ListenerAddr    string   `json:"listener_addr"`
	ListenerURL     string   `json:"listener_url"`
	ListenerEnabled bool     `json:"listener_enabled"`
	APIAddr         string   `json:"api_addr"`
	StateDir        string   `json:"state_dir"`
	TLSHosts        []string `json:"tls_hosts"`
	RotateTLS       bool     `json:"rotate_tls"`
	APIEnabled      bool     `json:"api_enabled"`
	Console         bool     `json:"console"`
}

func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		ListenerAddr:    "127.0.0.1:8443",
		ListenerURL:     "https://127.0.0.1:8443",
		ListenerEnabled: true,
		APIAddr:         "127.0.0.1:9443",
		StateDir:        "server-state",
		TLSHosts:        []string{"localhost", "127.0.0.1"},
		APIEnabled:      true,
		Console:         true,
	}
}

func LoadServerConfig(path string) (ServerConfig, error) {
	cfg := DefaultServerConfig()
	if path == "" {
		return cfg, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, err
	}
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cfg, err
	}
	if cfg.ListenerAddr == "" {
		cfg.ListenerAddr = "127.0.0.1:8443"
	}
	if cfg.ListenerURL == "" {
		cfg.ListenerURL = "https://" + cfg.ListenerAddr
	}
	if cfg.APIAddr == "" {
		cfg.APIAddr = "127.0.0.1:9443"
	}
	if cfg.StateDir == "" {
		cfg.StateDir = "server-state"
	}
	if len(cfg.TLSHosts) == 0 {
		cfg.TLSHosts = []string{"localhost", "127.0.0.1"}
	}
	return cfg, nil
}
