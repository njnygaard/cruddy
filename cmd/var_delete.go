package cmd

import (
	"fmt"

	"github.com/njnygaard/cruddy/internal/config"
	"github.com/njnygaard/cruddy/internal/variable"
	"github.com/spf13/cobra"
)

var varDeleteCmd = &cobra.Command{
	Use:   "delete <key>",
	Short: "Delete a variable from the active environment",
	Args:  cobra.ExactArgs(1),
	RunE:  runVarDelete,
}

func init() {
	varDeleteCmd.Flags().Bool("force", false, "Don't error if variable doesn't exist")
	varCmd.AddCommand(varDeleteCmd)
}

func runVarDelete(cmd *cobra.Command, args []string) error {
	key := args[0]
	force, _ := cmd.Flags().GetBool("force")

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	envName, err := activeEnv(cfg)
	if err != nil {
		return err
	}

	if err := variable.Delete(cfg, envName, key, force); err != nil {
		return err
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Deleted %s from environment %q\n", key, envName)
	return nil
}
