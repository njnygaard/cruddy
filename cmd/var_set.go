package cmd

import (
	"fmt"

	"github.com/njnygaard/cruddy/internal/config"
	"github.com/njnygaard/cruddy/internal/variable"
	"github.com/spf13/cobra"
)

var varSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a variable in the active environment",
	Args:  cobra.ExactArgs(2),
	RunE:  runVarSet,
}

func init() {
	varCmd.AddCommand(varSetCmd)
}

func runVarSet(cmd *cobra.Command, args []string) error {
	key, value := args[0], args[1]

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	envName, err := activeEnv(cfg)
	if err != nil {
		return err
	}

	if err := variable.Set(cfg, envName, key, value); err != nil {
		return err
	}

	if err := config.Save(cfg); err != nil {
		return err
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Set %s in environment %q\n", key, envName)
	return nil
}
