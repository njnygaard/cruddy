package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/njnygaard/cruddy/internal/collection"
	"github.com/njnygaard/cruddy/internal/config"
	"github.com/njnygaard/cruddy/internal/extractor"
	"github.com/njnygaard/cruddy/internal/output"
	"github.com/njnygaard/cruddy/internal/runner"
	"github.com/njnygaard/cruddy/internal/terminal"
	"github.com/njnygaard/cruddy/internal/variable"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run <endpoint-path>",
	Short: "Execute an endpoint script",
	Long:  `Execute a shell script from the collection with environment variables injected.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runRun,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		if len(args) != 0 {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return completionEndpoints()
	},
}

func init() {
	runCmd.Flags().StringSlice("extract", nil, "Extract value from JSON response (KEY=.jq.path, repeatable)")
	runCmd.Flags().Bool("dry-run", false, "Show what would execute without running")
	runCmd.Flags().Bool("raw", false, "Raw output, no formatting")
	runCmd.Flags().BoolP("silent", "s", false, "Suppress body output (useful with --extract)")
	runCmd.Flags().Duration("timeout", 30*time.Second, "Execution timeout")
	rootCmd.AddCommand(runCmd)
}

func runRun(cmd *cobra.Command, args []string) error {
	endpoint := args[0]
	extractSpecs, _ := cmd.Flags().GetStringSlice("extract")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	raw, _ := cmd.Flags().GetBool("raw")
	silent, _ := cmd.Flags().GetBool("silent")
	timeout, _ := cmd.Flags().GetDuration("timeout")

	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	envName, err := activeEnv(cfg)
	if err != nil {
		return err
	}

	collDir, err := config.CollectionDir()
	if err != nil {
		return err
	}

	scriptPath, err := collection.ResolveScript(collDir, endpoint)
	if err != nil {
		return err
	}

	verboseLog("Environment: %s", envName)
	verboseLog("Script: %s", scriptPath)

	env, exists := cfg.Environments[envName]
	if !exists {
		return fmt.Errorf("environment %q does not exist", envName)
	}

	vars := make(map[string]string)
	for k, v := range env.Variables {
		vars[k] = v
	}

	result, err := runner.Run(runner.Options{
		ScriptPath: scriptPath,
		Env:        vars,
		Timeout:    timeout,
		DryRun:     dryRun,
	})
	if err != nil {
		return err
	}

	isTTY := terminal.IsTerminal(os.Stdout)

	if result.Stderr != "" {
		fmt.Fprint(cmd.ErrOrStderr(), result.Stderr)
	}

	if isTTY && !raw {
		if result.HTTP != nil && result.MetaCount <= 1 {
			output.ResponseSummary(cmd.ErrOrStderr(), result.HTTP.StatusCode, result.HTTP.TimeTotal, result.HTTP.SizeDownload)
		}
		if result.Stdout != "" && !silent {
			if pretty, ok := output.PrettyJSON(result.Stdout); ok {
				fmt.Fprintln(cmd.OutOrStdout(), pretty)
			} else {
				fmt.Fprint(cmd.OutOrStdout(), result.Stdout)
			}
		}
	} else {
		if result.Stdout != "" && !silent {
			fmt.Fprint(cmd.OutOrStdout(), result.Stdout)
		}
	}

	if len(extractSpecs) > 0 && !dryRun {
		extractions, err := extractor.ParseExtractions(extractSpecs)
		if err != nil {
			return err
		}

		extracted, err := extractor.Extract(result.Stdout, extractions)
		if err != nil {
			return err
		}

		for k, v := range extracted {
			if err := variable.Set(cfg, envName, k, v); err != nil {
				return fmt.Errorf("saving extracted variable %s: %w", k, err)
			}
			verboseLog("Extracted %s = %s", k, v)
		}

		if err := config.Save(cfg); err != nil {
			return fmt.Errorf("saving config after extraction: %w", err)
		}

		if !raw {
			if isTTY {
				output.ExtractionTable(cmd.ErrOrStderr(), extracted)
			} else {
				for k := range extracted {
					fmt.Fprintf(cmd.ErrOrStderr(), "Extracted: %s\n", k)
				}
			}
		}
	}

	if result.ExitCode != 0 {
		os.Exit(result.ExitCode)
	}

	return nil
}
