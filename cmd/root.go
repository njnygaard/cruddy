package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/njnygaard/cruddy/internal/config"
	"github.com/njnygaard/cruddy/internal/terminal"
	"github.com/spf13/cobra"
)

var (
	flagEnv     string
	flagConfig  string
	flagVerbose bool
)

var rootCmd = &cobra.Command{
	Use:   "cruddy",
	Short: "A CLI tool for executing parameterized HTTP request scripts",
	Long:  `Cruddy executes parameterized HTTP requests defined as shell scripts in a collection directory, with named environments and variable management.`,
	SilenceUsage: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVarP(&flagEnv, "env", "e", "", "Override active environment")
	rootCmd.PersistentFlags().StringVar(&flagConfig, "config", "", "Override config file path")
	rootCmd.PersistentFlags().BoolVarP(&flagVerbose, "verbose", "v", false, "Verbose output")
}

func initConfig() {
	if flagConfig != "" {
		config.SetPathOverride(flagConfig)
	}
}

// loadConfig is a helper used by subcommands.
func loadConfig() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		if errors.Is(err, config.ErrNotFound) {
			msg := "Error: no .cruddy.yaml found in current or any parent directory. Run 'cruddy init' to initialize this collection."
			if terminal.IsTerminal(os.Stderr) {
				fmt.Fprintf(os.Stderr, "\033[31m%s\033[0m\n", msg)
			} else {
				fmt.Fprintln(os.Stderr, msg)
			}
			os.Exit(1)
		}
		return nil, err
	}
	return cfg, nil
}

// activeEnv returns the environment name to use, respecting the --env flag.
func activeEnv(cfg *config.Config) (string, error) {
	if flagEnv != "" {
		return flagEnv, nil
	}
	if cfg.DefaultEnv != "" {
		return cfg.DefaultEnv, nil
	}
	return "", fmt.Errorf("no active environment: set one with 'cruddy env switch <name>' or use --env")
}

// verboseLog prints a message only in verbose mode.
func verboseLog(format string, args ...interface{}) {
	if flagVerbose {
		fmt.Fprintf(os.Stderr, format+"\n", args...)
	}
}
