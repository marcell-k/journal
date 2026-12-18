package cmd

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/marcell-k/journal-tui/internal/store"

	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start a new block",
	RunE: func(cmd *cobra.Command, args []string) error {
		open, err := st.OpenBlock()
		if err != nil {
			return err
		}
		if open != nil {
			return &store.BlockStillOpenError{ID: open.ID}
		}

		reader := bufio.NewReader(os.Stdin)
		projectID, err := selectProject(reader)
		if err != nil {
			return err
		}

		outcome := askRequired(reader, "Outcome")
		contextReload := askRequired(reader, "Context reload")

		id, nextNum, err := st.StartBlock(projectID, outcome, contextReload, time.Time{})
		if err != nil {
			return err
		}
		fmt.Printf("Block #%d started (id=%d)\n", nextNum, id)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
