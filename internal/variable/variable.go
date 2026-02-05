package variable

import (
	"fmt"
	"regexp"
	"sort"

	"github.com/njnygaard/cruddy/internal/config"
)

var validName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// ValidateName checks that a variable name is a valid shell identifier.
func ValidateName(name string) error {
	if !validName.MatchString(name) {
		return fmt.Errorf("invalid variable name %q: must match [A-Za-z_][A-Za-z0-9_]*", name)
	}
	return nil
}

// Set sets a variable in the given environment.
func Set(cfg *config.Config, envName, key, value string) error {
	if err := ValidateName(key); err != nil {
		return err
	}

	env, exists := cfg.Environments[envName]
	if !exists {
		return fmt.Errorf("environment %q does not exist", envName)
	}

	if env.Variables == nil {
		env.Variables = make(map[string]string)
	}
	env.Variables[key] = value
	cfg.Environments[envName] = env
	return nil
}

// Get retrieves a variable value. Returns ("", false) if not found.
func Get(cfg *config.Config, envName, key string) (string, bool) {
	env, exists := cfg.Environments[envName]
	if !exists {
		return "", false
	}
	v, ok := env.Variables[key]
	return v, ok
}

// List returns sorted variable names for an environment.
func List(cfg *config.Config, envName string) ([]string, error) {
	env, exists := cfg.Environments[envName]
	if !exists {
		return nil, fmt.Errorf("environment %q does not exist", envName)
	}

	names := make([]string, 0, len(env.Variables))
	for k := range env.Variables {
		names = append(names, k)
	}
	sort.Strings(names)
	return names, nil
}

// Delete removes a variable from an environment.
func Delete(cfg *config.Config, envName, key string, force bool) error {
	env, exists := cfg.Environments[envName]
	if !exists {
		return fmt.Errorf("environment %q does not exist", envName)
	}

	if _, ok := env.Variables[key]; !ok {
		if force {
			return nil
		}
		return fmt.Errorf("variable %q not found in environment %q", key, envName)
	}

	delete(env.Variables, key)
	cfg.Environments[envName] = env
	return nil
}
