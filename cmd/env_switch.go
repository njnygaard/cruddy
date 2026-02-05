package cmd

import (
	"fmt"

	"github.com/njnygaard/cruddy/internal/config"
	"github.com/njnygaard/cruddy/internal/environment"
	"github.com/spf13/cobra"
)

var envSwitchCmd = &cobra.Command{
	Use:   "switch <name>",
	Short: "Set the default environment",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnvSwitch,
}

func init() {
	envCmd.AddCommand(envSwitchCmd)
}

func runEnvSwitch(cmd *cobra.Command, args []string) error {
	name := args[0]

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	if err := environment.Switch(cfg, name); err != nil {
		return err
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Switched to environment %q\n", name)
	return nil
}
