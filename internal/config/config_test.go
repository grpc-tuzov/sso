package config

import "testing"

// Start test:
//  go test -v ./internal/config/

func TestConfigLoad(t *testing.T) {
	t.Setenv("CONFIG_PATH", "../../config/local.yaml")

	cfg, err := Load()
	if err != nil {
		t.Errorf("Error loading config: %v", err)
	}

	t.Logf("Config: %+v", cfg)
}
