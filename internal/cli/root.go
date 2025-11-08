package cli

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "dockerclean",
	Short: "Automated Docker cleanup that actually works",
}

func Execute() {
	rootCmd.AddCommand(analyzeCmd)
	rootCmd.AddCommand(pruneCmd)
	rootCmd.Execute()
}
