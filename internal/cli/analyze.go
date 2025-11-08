package cli

import (
	"fmt"

	"github.com/pozadkey/dockerclean/internal/analyzer"
	"github.com/spf13/cobra"
)

var analyzeCmd = &cobra.Command{
	Use:   "analyze",
	Short: "Analyze Docker disk usage",
	Run: func(cmd *cobra.Command, args []string) {
		_, err := analyzer.AnalyzeDocker()
		if err != nil {
			fmt.Println("Error:", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(analyzeCmd)
}
