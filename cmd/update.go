package cmd

import (
	"bufio"
	"fmt"
	"os"

	"github.com/marcell-k/journal-tui/internal/store"

	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Update done notes / files-links on the currently open block, mid-session",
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

		doneNotes := askOptional(reader, "Done notes")
		deliverable := askOptional(reader, "Deliverable/checkpoint")
		filesLinks := askOptional(reader, "Files/links")

		if doneNotes == "" && deliverable == "" && filesLinks == "" {
			fmt.Println("Nothing entered, no changes made.")
			return nil
		}
		err = st.AppendBlockFields(open.ID, store.BlockAppend{
			DoneNotes:   doneNotes,
			Deliverable: deliverable,
			FilesLinks:  filesLinks,
		})
		if err != nil {
			return err
		}

		fmt.Printf("Block #%d updated (id=%d)\n", open.BlockNum, open.ID)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(updateCmd)
}
