package cmd

import (
	"fmt"

	"github.com/njnygaard/cruddy/internal/config"
	"github.com/spf13/cobra"
)

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Long:  `Set a top-level configuration value. Supported keys: collection_path, default_env.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runConfigSet,
}

func init() {
	configCmd.AddCommand(configSetCmd)
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	key, value := args[0], args[1]

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	switch key {
	case "collection_path":
		cfg.CollectionPath = value
	case "default_env":
		cfg.DefaultEnv = value
	default:
		return fmt.Errorf("unknown config key: %s (supported: collection_path, default_env)", key)
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Set %s = %s\n", key, value)
	return nil
}
