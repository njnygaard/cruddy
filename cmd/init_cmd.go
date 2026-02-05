package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/njnygaard/cruddy/internal/config"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize cruddy configuration",
	Long:  `Creates the config directory and a default config file with an initial environment.`,
	RunE:  runInit,
}

func init() {
	initCmd.Flags().StringP("collection", "c", "", "Collection directory path")
	initCmd.Flags().String("env-name", "default", "Initial environment name")
	_ = initCmd.MarkFlagRequired("collection")
	rootCmd.AddCommand(initCmd)
}

func runInit(cmd *cobra.Command, args []string) error {
	collectionPath, _ := cmd.Flags().GetString("collection")
	envName, _ := cmd.Flags().GetString("env-name")

	absPath, err := filepath.Abs(collectionPath)
	if err != nil {
		return fmt.Errorf("resolving collection path: %w", err)
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return fmt.Errorf("collection path does not exist: %s", absPath)
	}
	if !info.IsDir() {
		return fmt.Errorf("collection path is not a directory: %s", absPath)
	}

	cfgPath, err := config.Path()
	if err != nil {
		return err
	}

	if _, err := os.Stat(cfgPath); err == nil {
		return fmt.Errorf("config already exists at %s (delete it first to reinitialize)", cfgPath)
	}

	cfg := &config.Config{
		CollectionPath: absPath,
		DefaultEnv:     envName,
		Environments: map[string]config.Environment{
			envName: {
				Variables: make(map[string]string),
			},
		},
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Initialized cruddy config at %s\n", cfgPath)
	fmt.Fprintf(cmd.OutOrStdout(), "  Collection: %s\n", absPath)
	fmt.Fprintf(cmd.OutOrStdout(), "  Environment: %s\n", envName)
	return nil
}
