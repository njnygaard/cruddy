package environment

import (
	"fmt"
	"sort"

	"github.com/njnygaard/cruddy/internal/config"
)

// List returns sorted environment names.
func List(cfg *config.Config) []string {
	names := make([]string, 0, len(cfg.Environments))
	for name := range cfg.Environments {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// Create adds a new environment, optionally copying variables from another.
func Create(cfg *config.Config, name, copyFrom string) error {
	if _, exists := cfg.Environments[name]; exists {
		return fmt.Errorf("environment %q already exists", name)
	}

	env := config.Environment{
		Variables: make(map[string]string),
	}

	if copyFrom != "" {
		src, exists := cfg.Environments[copyFrom]
		if !exists {
			return fmt.Errorf("source environment %q does not exist", copyFrom)
		}
		for k, v := range src.Variables {
			env.Variables[k] = v
		}
	}

	cfg.Environments[name] = env
	return nil
}

// Delete removes an environment. Requires --force if it's the default.
func Delete(cfg *config.Config, name string, force bool) error {
	if _, exists := cfg.Environments[name]; !exists {
		return fmt.Errorf("environment %q does not exist", name)
	}

	if cfg.DefaultEnv == name && !force {
		return fmt.Errorf("cannot delete default environment %q without --force", name)
	}

	delete(cfg.Environments, name)

	if cfg.DefaultEnv == name {
		cfg.DefaultEnv = ""
	}
	return nil
}

// Switch sets the default environment.
func Switch(cfg *config.Config, name string) error {
	if _, exists := cfg.Environments[name]; !exists {
		return fmt.Errorf("environment %q does not exist", name)
	}
	cfg.DefaultEnv = name
	return nil
}
