package cmd

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/marcell-k/journal-tui/internal/util"

	"github.com/spf13/cobra"
)

var logCmd = &cobra.Command{
	Use:   "log",
	Short: "Log a shallow-work session that already happened, ending now",
	RunE: func(cmd *cobra.Command, args []string) error {
		reader := bufio.NewReader(os.Stdin)

		projectID, err := selectProject(reader)
		if err != nil {
			return err
		}

		outcome := askRequired(reader, "Outcome")
		description := askRequired(reader, "Description")
		hours := askFloat(reader, "Hours", 0.1, 24)

		end := util.Now()
		id, nextNum, err := st.LogShallowBlock(projectID, outcome, description, hours, end)
		if err != nil {
			return err
		}
		start := end.Add(-time.Duration(hours * float64(time.Hour)))
		fmt.Printf("Shallow block #%d logged (id=%d): %.1fh %s -> %s\n",
			nextNum, id, hours, start.Format("15:04"), end.Format("15:04"))
		return nil
	},
}

func init() {
	rootCmd.AddCommand(logCmd)
}
