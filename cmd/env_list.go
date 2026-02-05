package cmd

import (
	"fmt"

	"github.com/njnygaard/cruddy/internal/environment"
	"github.com/spf13/cobra"
)

var envListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all environments",
	RunE:  runEnvList,
}

func init() {
	envCmd.AddCommand(envListCmd)
}

func runEnvList(cmd *cobra.Command, args []string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	names := environment.List(cfg)
	if len(names) == 0 {
		fmt.Fprintln(cmd.OutOrStdout(), "No environments configured.")
		return nil
	}

	for _, name := range names {
		marker := "  "
		if name == cfg.DefaultEnv {
			marker = "* "
		}
		fmt.Fprintf(cmd.OutOrStdout(), "%s%s\n", marker, name)
	}
	return nil
}
