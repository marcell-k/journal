package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/marcell-k/journal-tui/internal/util"

	"github.com/spf13/cobra"
)

var goalDay string

var goalCmd = &cobra.Command{
	Use:   "goal",
	Short: "Manage weekly goals",
}

var goalAddCmd = &cobra.Command{
	Use:   "add <goal text>",
	Short: "Add a goal for this week (defaults to today)",
	Args:  cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		weekStart := util.CurrentWeekStart()
		goal := strings.Join(args, " ")

		day := util.Now().Format("Mon")
		if goalDay != "" {
			canonical, ok := util.ValidDays[strings.ToLower(goalDay)]
			if !ok {
				return fmt.Errorf("invalid day %q — use one of: mon tue wed thu fri sat sun", goalDay)
			}
			day = canonical
		}

		if _, err := st.AddGoal(weekStart, day, goal); err != nil {
			return err
		}
		fmt.Printf("Goal added for %s.\n", day)
		return nil
	},
}

var goalListCmd = &cobra.Command{
	Use:   "list",
	Short: "List this week's goals with reference numbers",
	RunE: func(cmd *cobra.Command, args []string) error {
		return printWeekGoals()
	},
}

var goalDoneCmd = &cobra.Command{
	Use:   "done <n>",
	Short: "Mark goal #n done (number from 'journal goal list', not the DB id)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 1 {
			return fmt.Errorf("goal number must be a positive integer, got %q", args[0])
		}

		id, err := goalIDForNumber(n)
		if err != nil {
			return err
		}

		if err := st.SetGoalDone(id, true); err != nil {
			return err
		}
		fmt.Printf("Goal #%d marked done.\n", n)
		return nil
	},
}

var goalEditCmd = &cobra.Command{
	Use:   "edit <n> <new goal text>",
	Short: "Edit goal #n's text (number from 'journal goal list', not the DB id)",
	Args:  cobra.MinimumNArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 1 {
			return fmt.Errorf("goal number must be a positive integer, got %q", args[0])
		}
		newText := strings.Join(args[1:], " ")

		id, err := goalIDForNumber(n)
		if err != nil {
			return err
		}

		if err := st.EditGoal(id, newText); err != nil {
			return err
		}
		fmt.Printf("Goal #%d updated.\n", n)
		return nil
	},
}

var goalDeleteCmd = &cobra.Command{
	Use:   "delete <n>",
	Short: "Delete goal #n (number from 'journal goal list', not the DB id)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 1 {
			return fmt.Errorf("goal number must be a positive integer, got %q", args[0])
		}

		id, err := goalIDForNumber(n)
		if err != nil {
			return err
		}

		if err := st.DeleteGoal(id); err != nil {
			return err
		}
		fmt.Printf("Goal #%d deleted.\n", n)
		return nil
	},
}

// goalIDForNumber resolves a 'journal goal list' display number (1-based, in
// list order) to the underlying DB id, for the current week.
func goalIDForNumber(n int) (int64, error) {
	goals, err := st.GoalsForWeek(util.CurrentWeekStart())
	if err != nil {
		return 0, err
	}
	if n < 1 || n > len(goals) {
		return 0, fmt.Errorf("no goal #%d this week — run 'journal goal list'", n)
	}
	return goals[n-1].ID, nil
}

// printWeekGoals is shared by 'goal list' and 'week' so numbering always matches.
func printWeekGoals() error {
	goals, err := st.GoalsForWeek(util.CurrentWeekStart())
	if err != nil {
		return err
	}
	for i, g := range goals {
		mark := " "
		if g.Done {
			mark = "x"
		}
		fmt.Printf("%d) [%s] %-4s %s\n", i+1, mark, g.Day, g.Goal)
	}
	return nil
}

func init() {
	goalAddCmd.Flags().StringVarP(&goalDay, "day", "d", "", "day override (mon/tue/wed/thu/fri/sat/sun), defaults to today")
	goalCmd.AddCommand(goalAddCmd, goalDoneCmd, goalEditCmd, goalDeleteCmd, goalListCmd)
	rootCmd.AddCommand(goalCmd)
}
