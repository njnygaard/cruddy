package config

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

// Config represents the top-level configuration.
type Config struct {
	CollectionPath string                 `yaml:"collection_path"`
	DefaultEnv     string                 `yaml:"default_env"`
	Environments   map[string]Environment `yaml:"environments"`
}

// Environment holds variables for a named environment.
type Environment struct {
	Variables map[string]string `yaml:"variables"`
}

var (
	cfgPathOverride string
	mu              sync.Mutex
)

// SetPathOverride sets a custom config file path (from --config flag).
func SetPathOverride(path string) {
	mu.Lock()
	defer mu.Unlock()
	cfgPathOverride = path
}

// Path returns the resolved config file path.
func Path() (string, error) {
	mu.Lock()
	override := cfgPathOverride
	mu.Unlock()

	if override != "" {
		return override, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolving home dir: %w", err)
	}
	return filepath.Join(home, ".config", "cruddy", "config.yaml"), nil
}

// Dir returns the config directory.
func Dir() (string, error) {
	p, err := Path()
	if err != nil {
		return "", err
	}
	return filepath.Dir(p), nil
}

// Load reads the config from disk. Returns a zero-value Config if the file
// does not exist.
func Load() (*Config, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return &Config{
				Environments: make(map[string]Environment),
			}, nil
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}
	if cfg.Environments == nil {
		cfg.Environments = make(map[string]Environment)
	}
	return &cfg, nil
}

// Save writes the config to disk with mode 0600.
func Save(cfg *Config) error {
	p, err := Path()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshaling config: %w", err)
	}

	if err := os.WriteFile(p, data, 0600); err != nil {
		return fmt.Errorf("writing config: %w", err)
	}
	return nil
}
