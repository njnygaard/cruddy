package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var configGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get a configuration value",
	Long:  `Get a top-level configuration value. Supported keys: collection_path, default_env.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runConfigGet,
}

func init() {
	configCmd.AddCommand(configGetCmd)
}

func runConfigGet(cmd *cobra.Command, args []string) error {
	key := args[0]

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	var value string
	switch key {
	case "collection_path":
		value = cfg.CollectionPath
	case "default_env":
		value = cfg.DefaultEnv
	default:
		return fmt.Errorf("unknown config key: %s (supported: collection_path, default_env)", key)
	}

	fmt.Fprintln(cmd.OutOrStdout(), value)
	return nil
}
