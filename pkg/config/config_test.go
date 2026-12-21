package config

import (
	"path/filepath"
	"testing"
)

// TestLoadSaveConfigRoundTrip verifies atomic JSON persistence and default fallbacks.
func TestLoadSaveConfigRoundTrip(t *testing.T) {
	tmp := filepath.Join(t.TempDir(), "tower.json")
	cfg := DefaultConfig()
	cfg.ControlHost = "10.0.0.5"
	cfg.ControlPort = 32442
	cfg.WpokemonHookURL = "http://127.0.0.1:48999/hook"

	if err := SaveToPath(tmp, cfg); err != nil {
		t.Fatalf("SaveToPath failed: %v", err)
	}
	loaded, err := LoadFromPath(tmp)
	if err != nil {
		t.Fatalf("LoadFromPath failed: %v", err)
	}
	if loaded.ControlHost != "10.0.0.5" || loaded.ControlPort != 32442 {
		t.Fatalf("unexpected loaded config: %+v", loaded)
	}
	if loaded.BaseControlURL() != "http://10.0.0.5:32442" {
		t.Fatalf("unexpected BaseControlURL: %s", loaded.BaseControlURL())
	}
	if loaded.BaseMLflowURL() != "http://192.168.10.252:23435" {
		t.Fatalf("unexpected BaseMLflowURL: %s", loaded.BaseMLflowURL())
	}
}
