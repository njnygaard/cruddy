package cmd

import (
	"fmt"

	"github.com/njnygaard/cruddy/internal/collection"
	"github.com/njnygaard/cruddy/internal/config"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List endpoints in the collection",
	RunE:  runList,
}

func init() {
	listCmd.Flags().Bool("flat", false, "Flat listing instead of tree")
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	flat, _ := cmd.Flags().GetBool("flat")

	_, err := loadConfig()
	if err != nil {
		return err
	}

	collDir, err := config.CollectionDir()
	if err != nil {
		return err
	}

	root, err := collection.Walk(collDir)
	if err != nil {
		return err
	}

	if flat {
		paths := collection.Flatten(root)
		for _, p := range paths {
			fmt.Fprintln(cmd.OutOrStdout(), p)
		}
		return nil
	}

	printTree(cmd, root.Children, "")
	return nil
}

func printTree(cmd *cobra.Command, entries []*collection.Entry, prefix string) {
	for i, entry := range entries {
		isLast := i == len(entries)-1
		connector := "├── "
		if isLast {
			connector = "└── "
		}

		if entry.IsDir {
			fmt.Fprintf(cmd.OutOrStdout(), "%s%s%s/\n", prefix, connector, entry.Name)
			childPrefix := prefix
			if isLast {
				childPrefix += "    "
			} else {
				childPrefix += "│   "
			}
			printTree(cmd, entry.Children, childPrefix)
		} else {
			fmt.Fprintf(cmd.OutOrStdout(), "%s%s%s\n", prefix, connector, entry.Name)
		}
	}
}

// completionEndpoints returns endpoint paths for shell completion.
func completionEndpoints() ([]string, cobra.ShellCompDirective) {
	_, err := config.Load()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	collDir, err := config.CollectionDir()
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	root, err := collection.Walk(collDir)
	if err != nil {
		return nil, cobra.ShellCompDirectiveNoFileComp
	}

	paths := collection.Flatten(root)
	return paths, cobra.ShellCompDirectiveNoFileComp
}
