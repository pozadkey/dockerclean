package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/pozadkey/dockerclean/internal/cleaner"
	"github.com/spf13/cobra"
)

var safe bool

var pruneCmd = &cobra.Command{
	Use:   "prune",
	Short: "Prune Docker resources safely or fully",
	Run: func(cmd *cobra.Command, args []string) {
		c := cleaner.NewCleaner()
		if safe {
			cleared := c.SafePrune()
			if cleared {
				color.New(color.FgGreen).Println("Safe prune executed")
			} else {
				color.New(color.FgGreen).Println("Nothing to clear. Safe prune did not remove anything.")
			}
			return
		}

		color.New(color.FgYellow).Println("WARNING: This will remove all unused Docker resources.")
		fmt.Print("Are you sure? (y/N): ")
		reader := bufio.NewReader(os.Stdin)
		resp, _ := reader.ReadString('\n')
		resp = strings.TrimSpace(strings.ToLower(resp))
		if resp != "y" {
			color.New(color.FgGreen).Println("Prune cancelled")
			return
		}

		cleared := c.Prune()
		if cleared {
			color.New(color.FgRed).Println("Normal prune executed")
		} else {
			color.New(color.FgGreen).Println("Nothing to clear. Normal prune did not remove anything.")
		}
	},
}

func init() {
	pruneCmd.Flags().BoolVar(&safe, "safe", false, "Perform a safe prune")
	rootCmd.AddCommand(pruneCmd)
}
