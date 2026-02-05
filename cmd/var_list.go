package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/njnygaard/cruddy/internal/sensitive"
	"github.com/njnygaard/cruddy/internal/variable"
	"github.com/spf13/cobra"
)

var varListCmd = &cobra.Command{
	Use:   "list",
	Short: "List variables in the active environment",
	RunE:  runVarList,
}

func init() {
	varListCmd.Flags().Bool("show-values", false, "Show variable values (sensitive values are masked by default)")
	varCmd.AddCommand(varListCmd)
}

func runVarList(cmd *cobra.Command, args []string) error {
	showValues, _ := cmd.Flags().GetBool("show-values")

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	envName, err := activeEnv(cfg)
	if err != nil {
		return err
	}

	names, err := variable.List(cfg, envName)
	if err != nil {
		return err
	}

	if len(names) == 0 {
		fmt.Fprintf(cmd.OutOrStdout(), "No variables in environment %q.\n", envName)
		return nil
	}

	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
	for _, name := range names {
		if showValues {
			value, _ := variable.Get(cfg, envName, name)
			fmt.Fprintf(w, "%s\t%s\n", name, value)
		} else {
			display := "(set)"
			if sensitive.IsSensitive(name) {
				display = "(set, sensitive)"
			}
			value, _ := variable.Get(cfg, envName, name)
			if value == "" {
				display = "(empty)"
			}
			fmt.Fprintf(w, "%s\t%s\n", name, display)
		}
	}
	return w.Flush()
}
