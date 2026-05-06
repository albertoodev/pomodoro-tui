package config

import (
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.WorkDuration != 25 {
		t.Errorf("Expected 25, got %d", cfg.WorkDuration)
	}
	if !cfg.Notifications {
		t.Error("Expected notifications to be true by default")
	}
}

func TestLoad(t *testing.T) {
	cfg := Load()
	if cfg.WorkDuration == 0 {
		t.Error("Loaded config should not have zero WorkDuration")
	}
}
