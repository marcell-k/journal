package cmd

import (
	"fmt"
	"github.com/marcell-k/journal-tui/internal/util"

	"github.com/spf13/cobra"
)

var weekCmd = &cobra.Command{
	Use:   "week",
	Short: "Show current week's goals and blocks",
	RunE: func(cmd *cobra.Command, args []string) error {
		weekStart := util.CurrentWeekStart()

		fmt.Println("=== Weekly Goals ===")
		if err := printWeekGoals(); err != nil {
			return err
		}

		fmt.Println("\n=== Blocks ===")
		blockRows, err := conn.Query(
			`SELECT CAST(date AS TEXT), block_num, COALESCE(outcome, ''), focus_quality, COALESCE(next_step, '')
			 FROM blocks
			 WHERE CAST(date AS TEXT) >= ?
			 ORDER BY CAST(date AS TEXT), block_num`,
			weekStart,
		)
		if err != nil {
			return err
		}
		defer blockRows.Close()

		for blockRows.Next() {
			var date, outcome, nextStep string
			var blockNum int
			var focus *float64
			if err := blockRows.Scan(&date, &blockNum, &outcome, &focus, &nextStep); err != nil {
				return err
			}
			focusStr := "-"
			if focus != nil {
				focusStr = fmt.Sprintf("%.1f", *focus)
			}
			fmt.Printf("%s #%d  focus:%s  %s  -> next: %s\n", util.DateOnly(date), blockNum, focusStr, outcome, nextStep)
		}
		if err := blockRows.Err(); err != nil {
			return err
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(weekCmd)
}
