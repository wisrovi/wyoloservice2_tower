package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

// TowerConfig stores shared NeuralForge Tower settings synchronized with wyoloservice2_extension.
type TowerConfig struct {
	ControlHost     string `json:"controlHost"`
	ControlPort     int    `json:"controlPort"`
	MLflowHost      string `json:"mlflowHost"`
	MLflowPort      int    `json:"mlflowPort"`
	TowerPort       int    `json:"towerPort"`
	SoundEnabled    bool   `json:"soundEnabled"`
	DiscreteMode    bool   `json:"discreteMode"`
	WpokemonHookURL   string `json:"wpokemonHookUrl,omitempty"`
	CdnURL            string `json:"cdnUrl,omitempty"`
	DemoButtonVisible *bool  `json:"demoButtonVisible,omitempty"`
}

// ShowDemoButton reports whether the visual hammer emulator button should be shown.
// Defaults to false; the underlying /demo/step engine always remains active even when hidden.
func (c TowerConfig) ShowDemoButton() bool {
	if c.DemoButtonVisible == nil {
		return false
	}
	return *c.DemoButtonVisible
}

// DefaultConfig returns production defaults targeting the Kubernetes NodePort API and MLflow.
func DefaultConfig() TowerConfig {
	return TowerConfig{
		ControlHost:  "192.168.1.71",
		ControlPort:  32442,
		MLflowHost:   "192.168.10.252",
		MLflowPort:   23435,
		TowerPort:    48731,
		SoundEnabled: true,
		DiscreteMode: false,
	}
}

// BaseControlURL returns the HTTP base URL for the NeuralForge Control Server API.
func (c TowerConfig) BaseControlURL() string {
	return fmt.Sprintf("http://%s:%d", c.ControlHost, c.ControlPort)
}

// BaseMLflowURL returns the HTTP base URL for the MLflow Tracking Server.
func (c TowerConfig) BaseMLflowURL() string {
	host := c.MLflowHost
	if host == "" {
		host = c.ControlHost
	}
	return fmt.Sprintf("http://%s:%d", host, c.MLflowPort)
}

// Dir returns the user-level ~/.neuralforge directory path.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".neuralforge"), nil
}

var fileMu sync.Mutex

// LoadFromPath reads TowerConfig from path, falling back to defaults for unset fields.
func LoadFromPath(path string) (TowerConfig, error) {
	cfg := DefaultConfig()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return DefaultConfig(), err
	}
	if cfg.ControlHost == "" {
		cfg.ControlHost = DefaultConfig().ControlHost
	}
	if cfg.ControlPort <= 0 {
		cfg.ControlPort = DefaultConfig().ControlPort
	}
	if cfg.MLflowPort <= 0 {
		cfg.MLflowPort = DefaultConfig().MLflowPort
	}
	if cfg.TowerPort <= 0 {
		cfg.TowerPort = DefaultConfig().TowerPort
	}
	return cfg, nil
}

// SaveToPath persists TowerConfig atomically to the given JSON path.
func SaveToPath(path string, cfg TowerConfig) error {
	fileMu.Lock()
	defer fileMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
