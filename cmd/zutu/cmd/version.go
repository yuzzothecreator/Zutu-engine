package cmd

import (
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print Zutu Engine version",
	Run: func(cmd *cobra.Command, args []string) {
		printVersion()
	},
}
