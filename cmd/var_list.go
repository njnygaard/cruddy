package cmd

import (
	"fmt"
	"strings"
	"text/tabwriter"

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

var sensitivePatterns = []string{"TOKEN", "SECRET", "PASSWORD", "KEY"}

func isSensitive(name string) bool {
	upper := strings.ToUpper(name)
	for _, p := range sensitivePatterns {
		if strings.Contains(upper, p) {
			return true
		}
	}
	return false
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
			if isSensitive(name) {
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
