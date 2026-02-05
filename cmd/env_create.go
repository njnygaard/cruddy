package cmd

import (
	"fmt"

	"github.com/njnygaard/cruddy/internal/config"
	"github.com/njnygaard/cruddy/internal/environment"
	"github.com/spf13/cobra"
)

var envCreateCmd = &cobra.Command{
	Use:   "create <name>",
	Short: "Create a new environment",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnvCreate,
}

func init() {
	envCreateCmd.Flags().String("copy-from", "", "Copy variables from an existing environment")
	envCmd.AddCommand(envCreateCmd)
}

func runEnvCreate(cmd *cobra.Command, args []string) error {
	name := args[0]
	copyFrom, _ := cmd.Flags().GetString("copy-from")

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	if err := environment.Create(cfg, name, copyFrom); err != nil {
		return err
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	msg := fmt.Sprintf("Created environment %q", name)
	if copyFrom != "" {
		msg += fmt.Sprintf(" (copied from %q)", copyFrom)
	}
	fmt.Fprintln(cmd.OutOrStdout(), msg)
	return nil
}
