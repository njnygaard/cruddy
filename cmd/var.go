package cmd

import (
	"github.com/spf13/cobra"
)

var varCmd = &cobra.Command{
	Use:   "var",
	Short: "Manage environment variables",
}

func init() {
	rootCmd.AddCommand(varCmd)
}
