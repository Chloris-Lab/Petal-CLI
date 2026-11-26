package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

type Config struct {
	DefaultModel string  `json:"default_model,omitempty"`
	ModelsDir    string  `json:"models_dir,omitempty"`
	EnginePath   string  `json:"engine_path,omitempty"`
	Temperature  float64 `json:"temperature,omitempty"`
	MaxTokens    int     `json:"max_tokens,omitempty"`
	RegistryURL  string  `json:"registry_url,omitempty"`
}

func Defaults() Config {
	return Config{
		ModelsDir:   DefaultModelsDir(),
		Temperature: 0.5,
		MaxTokens:   256,
	}
}

func env(names ...string) string {
	for _, name := range names {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	return ""
}

func DefaultModelsDir() string {
	if v := env("PETAL_MODELS_DIR", "MINI_MODELS_DIR"); v != "" {
		return v
	}
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "petal", "models")
	case "windows":
		if appdata := os.Getenv("APPDATA"); appdata != "" {
			return filepath.Join(appdata, "petal", "models")
		}
		return filepath.Join(home, "AppData", "Roaming", "petal", "models")
	default:
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			return filepath.Join(xdg, "petal", "models")
		}
		return filepath.Join(home, ".local", "share", "petal", "models")
	}
}

func ConfigFilePath() string {
	if v := env("PETAL_CONFIG", "MINI_CONFIG"); v != "" {
		return v
	}
	return configFilePathFor("petal")
}

func legacyConfigFilePath() string {
	return configFilePathFor("mini")
}

func configFilePathFor(name string) string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", name, "config.json")
	case "windows":
		if appdata := os.Getenv("APPDATA"); appdata != "" {
			return filepath.Join(appdata, name, "config.json")
		}
		return filepath.Join(home, "AppData", "Roaming", name, "config.json")
	default:
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			return filepath.Join(xdg, name, "config.json")
		}
		return filepath.Join(home, ".config", name, "config.json")
	}
}

func Load() (Config, error) {
	cfg := Defaults()
	path := ConfigFilePath()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) && path == configFilePathFor("petal") {
		legacy := legacyConfigFilePath()
		if legacyData, legacyErr := os.ReadFile(legacy); legacyErr == nil {
			path, data, err = legacy, legacyData, nil
		}
	}
	if err != nil {
		if os.IsNotExist(err) {
			return applyEnv(cfg), nil
		}
		return cfg, fmt.Errorf("read config %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %s: %w", path, err)
	}
	if cfg.ModelsDir == "" {
		cfg.ModelsDir = DefaultModelsDir()
	}
	if cfg.Temperature == 0 {
		cfg.Temperature = 0.5
	}
	if cfg.MaxTokens == 0 {
		cfg.MaxTokens = 256
	}
	return applyEnv(cfg), nil
}

func applyEnv(cfg Config) Config {
	if v := env("PETAL_MODELS_DIR", "MINI_MODELS_DIR"); v != "" {
		cfg.ModelsDir = v
	}
	if v := env("PETAL_DEFAULT_MODEL", "MINI_DEFAULT_MODEL"); v != "" {
		cfg.DefaultModel = v
	}
	if v := env("PETAL_ENGINE_PATH", "MINI_ENGINE_PATH"); v != "" {
		cfg.EnginePath = v
	}
	return cfg
}

func Save(cfg Config) error {
	path := ConfigFilePath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
