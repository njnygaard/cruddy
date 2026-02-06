package cmd

import (
	"fmt"
	"os"

	"github.com/njnygaard/cruddy/internal/config"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize a cruddy collection in the current directory",
	Long:  `Creates a .cruddy.yaml config file in the current working directory with an initial environment.`,
	RunE:  runInit,
}

func init() {
	initCmd.Flags().String("env-name", "default", "Initial environment name")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	envName, _ := cmd.Flags().GetString("env-name")

	cfgPath, err := config.Path()
	if err != nil {
		return err
	}

	if _, err := os.Stat(cfgPath); err == nil {
		return fmt.Errorf("config already exists at %s (delete it first to reinitialize)", cfgPath)
	}

	cfg := &config.Config{
		DefaultEnv: envName,
		Environments: map[string]config.Environment{
			envName: {
				Variables: make(map[string]string),
			},
		},
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Initialized cruddy collection at %s\n", cfgPath)
	fmt.Fprintf(cmd.OutOrStdout(), "  Environment: %s\n", envName)
	return nil
}
