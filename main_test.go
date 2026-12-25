package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Szmelc-INC/ultimate-tui/internal/config"
	"github.com/Szmelc-INC/ultimate-tui/internal/engine"
)

func TestNearestCommand(t *testing.T) {
	for in, want := range map[string]string{"rnu": "run", "val": "validate", "demi": "demo", "rendr": "render", "qqqqqq": ""} {
		if got := nearestCommand(in); got != want {
			t.Errorf("nearestCommand(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEmbeddedTourAndStarterAreValid(t *testing.T) {
	for name, src := range map[string][]byte{"tour": tourConfig, "starter": starterConfig} {
		cfg, err := config.Parse(src)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := engine.New(cfg); err != nil {
			t.Fatalf("%s: engine.New: %v", name, err)
		}
	}
}

func TestCmdNewWritesOnceAndNeverOverwrites(t *testing.T) {
	p := filepath.Join(t.TempDir(), "my.json")
	if rc := cmdNew([]string{p}); rc != 0 {
		t.Fatalf("first new rc = %d", rc)
	}
	if _, err := config.Load(p); err != nil {
		t.Fatalf("starter does not load: %v", err)
	}
	if err := os.WriteFile(p, []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	if rc := cmdNew([]string{p}); rc == 0 {
		t.Fatal("second new should refuse an existing file")
	}
	if b, _ := os.ReadFile(p); string(b) != "mine" {
		t.Fatalf("existing file was overwritten: %q", b)
	}
}

func TestLoadConfigExplainsMissingFile(t *testing.T) {
	_, err := loadConfig(filepath.Join(t.TempDir(), "nope.json"))
	if err == nil || !strings.Contains(err.Error(), "not found") || !strings.Contains(err.Error(), "ultui demo") {
		t.Fatalf("missing-file error not actionable: %v", err)
	}
	_, err = loadConfig(t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "is a directory") {
		t.Fatalf("directory error not actionable: %v", err)
	}
}
