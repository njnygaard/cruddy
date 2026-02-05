package cmd

import (
	"fmt"

	"github.com/njnygaard/cruddy/internal/config"
	"github.com/njnygaard/cruddy/internal/environment"
	"github.com/spf13/cobra"
)

var envDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete an environment",
	Args:  cobra.ExactArgs(1),
	RunE:  runEnvDelete,
}

func init() {
	envDeleteCmd.Flags().Bool("force", false, "Force deletion even if it's the default environment")
	envCmd.AddCommand(envDeleteCmd)
}

func runEnvDelete(cmd *cobra.Command, args []string) error {
	name := args[0]
	force, _ := cmd.Flags().GetBool("force")

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	if err := environment.Delete(cfg, name, force); err != nil {
		return err
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Deleted environment %q\n", name)
	return nil
}
