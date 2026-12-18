package cmd

import (
	"bufio"
	"fmt"
	"os"

	"github.com/marcell-k/journal-tui/internal/store"

	"github.com/spf13/cobra"
)

var closeCmd = &cobra.Command{
	Use:   "close",
	Short: "Close the most recent open block",
	RunE: func(cmd *cobra.Command, args []string) error {
		open, err := st.OpenBlock()
		if err != nil {
			return err
		}
		if open == nil {
			fmt.Println("No open block found. Run 'journal start' first.")
			return nil
		}

		reader := bufio.NewReader(os.Stdin)

		done := askRequired(reader, "Done")
		notDone := askRequired(reader, "Not done")
		nextStep := askRequired(reader, "Exact next step to start with")
		filesLinks := askOptional(reader, "Files/links")
		focus := askFloat(reader, "Focus quality", 1, 10)
		tweak := askOptional(reader, "One tweak for next block")

		err = st.CloseBlock(open.ID, store.CloseBlockInput{
			DoneNotes:    done,
			NotDoneNotes: notDone,
			NextStep:     nextStep,
			FilesLinks:   filesLinks,
			Focus:        focus,
			Tweak:        tweak,
		})
		if err != nil {
			return err
		}
		fmt.Printf("Block #%d closed (id=%d)\n", open.BlockNum, open.ID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(closeCmd)
}
