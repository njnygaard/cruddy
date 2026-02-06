package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"gopkg.in/yaml.v3"
)

// ErrNotFound is returned by Load when .cruddy.yaml does not exist in the
// current working directory (or overridden path).
var ErrNotFound = errors.New("config file not found")

// Config represents the top-level configuration.
type Config struct {
	DefaultEnv   string                 `yaml:"default_env"`
	Environments map[string]Environment `yaml:"environments"`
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

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("resolving working directory: %w", err)
	}
	return filepath.Join(cwd, ".cruddy.yaml"), nil
}

// CollectionDir returns the directory containing the config file (the
// collection root).
func CollectionDir() (string, error) {
	p, err := Path()
	if err != nil {
		return "", err
	}
	return filepath.Dir(p), nil
}

// Load reads the config from disk. Returns ErrNotFound if the config file
// does not exist.
func Load() (*Config, error) {
	p, err := Path()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotFound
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
