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

const configFileName = ".cruddy.yaml"

// Path returns the resolved config file path. It walks up from the current
// working directory until it finds a .cruddy.yaml file, similar to how git
// finds .git. Returns ErrNotFound if no config file exists in any ancestor.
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

	dir := cwd
	for {
		candidate := filepath.Join(dir, configFileName)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", ErrNotFound
		}
		dir = parent
	}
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
