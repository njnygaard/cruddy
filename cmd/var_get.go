package cmd

import (
	"fmt"

	"github.com/njnygaard/cruddy/internal/variable"
	"github.com/spf13/cobra"
)

var varGetCmd = &cobra.Command{
	Use:   "get <key>",
	Short: "Get a variable value from the active environment",
	Args:  cobra.ExactArgs(1),
	RunE:  runVarGet,
}

func init() {
	varCmd.AddCommand(varGetCmd)
}

func runVarGet(cmd *cobra.Command, args []string) error {
	key := args[0]

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	envName, err := activeEnv(cfg)
	if err != nil {
		return err
	}

	value, ok := variable.Get(cfg, envName, key)
	if !ok {
		return fmt.Errorf("variable %q not found in environment %q", key, envName)
	}

	fmt.Fprintln(cmd.OutOrStdout(), value)
	return nil
}
