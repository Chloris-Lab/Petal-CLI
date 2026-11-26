package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultModelsDirRespectsEnv(t *testing.T) {
	t.Setenv("PETAL_MODELS_DIR", "/tmp/petal-models-test")
	if got := DefaultModelsDir(); got != "/tmp/petal-models-test" {
		t.Fatalf("got %q", got)
	}
}

func TestLegacyModelsDirEnvFallback(t *testing.T) {
	t.Setenv("PETAL_MODELS_DIR", "")
	t.Setenv("MINI_MODELS_DIR", "/tmp/mini-models-test")
	if got := DefaultModelsDir(); got != "/tmp/mini-models-test" {
		t.Fatalf("got %q", got)
	}
}

func TestLoadMissingFileGivesDefaults(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PETAL_CONFIG", filepath.Join(dir, "config.json"))
	t.Setenv("PETAL_MODELS_DIR", filepath.Join(dir, "models"))
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MaxTokens != 256 || cfg.Temperature != 0.5 {
		t.Fatalf("bad defaults: %+v", cfg)
	}
}

func TestSaveRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PETAL_CONFIG", filepath.Join(dir, "config.json"))
	t.Setenv("PETAL_MODELS_DIR", "")
	cfg := Defaults()
	cfg.DefaultModel = "petal-1-150M"
	if err := Save(cfg); err != nil {
		t.Fatal(err)
	}
	back, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if back.DefaultModel != "petal-1-150M" {
		t.Fatalf("got %+v", back)
	}
}

func TestEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PETAL_CONFIG", filepath.Join(dir, "config.json"))
	t.Setenv("PETAL_MODELS_DIR", filepath.Join(dir, "env-models"))
	t.Setenv("PETAL_DEFAULT_MODEL", "env-model")
	t.Setenv("PETAL_ENGINE_PATH", "/tmp/fake_engine.py")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultModel != "env-model" {
		t.Fatalf("got %q", cfg.DefaultModel)
	}
	if cfg.ModelsDir != filepath.Join(dir, "env-models") {
		t.Fatalf("got %q", cfg.ModelsDir)
	}
	if cfg.EnginePath != "/tmp/fake_engine.py" {
		t.Fatalf("got %q", cfg.EnginePath)
	}
}

func TestLegacyEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PETAL_CONFIG", filepath.Join(dir, "config.json"))
	t.Setenv("PETAL_MODELS_DIR", "")
	t.Setenv("PETAL_DEFAULT_MODEL", "")
	t.Setenv("PETAL_ENGINE_PATH", "")
	t.Setenv("MINI_MODELS_DIR", filepath.Join(dir, "legacy-models"))
	t.Setenv("MINI_DEFAULT_MODEL", "legacy-model")
	t.Setenv("MINI_ENGINE_PATH", "/tmp/legacy_engine.py")
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultModel != "legacy-model" {
		t.Fatalf("got %q", cfg.DefaultModel)
	}
	if cfg.ModelsDir != filepath.Join(dir, "legacy-models") {
		t.Fatalf("got %q", cfg.ModelsDir)
	}
	if cfg.EnginePath != "/tmp/legacy_engine.py" {
		t.Fatalf("got %q", cfg.EnginePath)
	}
}

func TestLegacyConfigEnvFallback(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy-config.json")
	if err := os.WriteFile(path, []byte(`{"default_model":"legacy-file-model"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PETAL_CONFIG", "")
	t.Setenv("MINI_CONFIG", path)
	t.Setenv("PETAL_MODELS_DIR", filepath.Join(dir, "models"))
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultModel != "legacy-file-model" {
		t.Fatalf("got %+v", cfg)
	}
}

func TestLegacyDefaultConfigFileFallback(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("PETAL_CONFIG", "")
	t.Setenv("MINI_CONFIG", "")
	legacy := legacyConfigFilePath()
	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte(`{"default_model":"legacy-default-model"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DefaultModel != "legacy-default-model" {
		t.Fatalf("got %+v", cfg)
	}
}

func TestDefaultConfigPaths(t *testing.T) {
	t.Setenv("PETAL_CONFIG", "")
	t.Setenv("MINI_CONFIG", "")
	if !strings.HasSuffix(ConfigFilePath(), filepath.Join("petal", "config.json")) {
		t.Fatalf("got %q", ConfigFilePath())
	}
	if !strings.HasSuffix(legacyConfigFilePath(), filepath.Join("mini", "config.json")) {
		t.Fatalf("got %q", legacyConfigFilePath())
	}
}
