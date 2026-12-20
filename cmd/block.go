package cmd

import (
	"bufio"
	"database/sql"
	"fmt"
	"github.com/marcell-k/journal-tui/internal/store"
	"github.com/marcell-k/journal-tui/internal/util"
	"os"
	"strconv"
	"time"

	"github.com/spf13/cobra"
)

var (
	blockFrom    string
	blockTo      string
	blockProject string
)

var blockCmd = &cobra.Command{
	Use:   "block",
	Short: "View individual blocks (past or present)",
}

var blockReassignCmd = &cobra.Command{
	Use:   "reassign <block_id> <project_id>",
	Short: "Change which project a block is assigned to",
	Args:  cobra.ExactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		blockID, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("block id must be an integer, got %q", args[0])
		}
		projectID, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Errorf("project id must be an integer, got %q", args[1])
		}

		projectName, err := st.ReassignBlock(int64(blockID), int64(projectID))
		if err != nil {
			return err
		}

		fmt.Printf("Block id=%d reassigned to project %q (id=%d)\n", blockID, projectName, projectID)
		return nil
	},
}

var blockUpdateCmd = &cobra.Command{
	Use:   "update <id>",
	Short: "Edit the text fields of an existing block (times are fixed)",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("block id must be an integer, got %q", args[0])
		}

		detail, err := st.BlockDetail(int64(id))
		if err == sql.ErrNoRows {
			return fmt.Errorf("no block with id %d", id)
		}
		if err != nil {
			return err
		}
		blockNum := detail.BlockNum
		outcome, contextReload, deliverable := detail.Outcome, detail.ContextReload, detail.Deliverable
		doneNotes, notDoneNotes, nextStep := detail.DoneNotes, detail.NotDoneNotes, detail.NextStep
		filesLinks, tweak := detail.FilesLinks, detail.Tweak
		notes := detail.Notes

		reader := bufio.NewReader(os.Stdin)
		askField := func(label string, cur *sql.NullString) bool {
			shown := cur.String
			if !cur.Valid || shown == "" {
				shown = "(empty)"
			}
			fmt.Printf("%s [%s] (leave blank to keep): ", label, shown)
			text := readLine(reader)
			if text == "" {
				return false
			}
			*cur = sql.NullString{String: text, Valid: true}
			return true
		}

		fields := []struct {
			label string
			cur   *sql.NullString
		}{
			{"Outcome", &outcome},
			{"Context reload", &contextReload},
			{"Deliverable", &deliverable},
			{"Done notes", &doneNotes},
			{"Not done notes", &notDoneNotes},
			{"Next step", &nextStep},
			{"Files/links", &filesLinks},
			{"Note", &notes},
			{"Tweak", &tweak},
		}

		changed := false
		for _, f := range fields {
			if askField(f.label, f.cur) {
				changed = true
			}
		}
		if !changed {
			fmt.Println("Nothing changed.")
			return nil
		}

		strPtr := func(v sql.NullString) *string {
			if !v.Valid {
				return nil
			}
			s := v.String
			return &s
		}
		err = st.UpdateBlockFields(int64(id), store.BlockUpdate{
			Outcome:       strPtr(outcome),
			ContextReload: strPtr(contextReload),
			Deliverable:   strPtr(deliverable),
			DoneNotes:     strPtr(doneNotes),
			NotDoneNotes:  strPtr(notDoneNotes),
			NextStep:      strPtr(nextStep),
			FilesLinks:    strPtr(filesLinks),
			Notes:         strPtr(notes),
			Tweak:         strPtr(tweak),
		})
		if err != nil {
			return err
		}

		fmt.Printf("Block #%d updated (id=%d)\n", blockNum, id)
		return nil
	},
}

var blockForCmd = &cobra.Command{
	Use:   "for <project name or id>",
	Short: "List all blocks for a project, by name or id",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		arg := args[0]

		var projectID int
		var projectName string
		var err error
		if id, convErr := strconv.Atoi(arg); convErr == nil {
			err = conn.QueryRow(`SELECT id, name FROM projects WHERE id = ?`, id).Scan(&projectID, &projectName)
		} else {
			err = conn.QueryRow(`SELECT id, name FROM projects WHERE name = ?`, arg).Scan(&projectID, &projectName)
		}
		if err == sql.ErrNoRows {
			return fmt.Errorf("no project matching %q", arg)
		}
		if err != nil {
			return err
		}

		rows, err := conn.Query(`
			SELECT id, date, block_num, outcome, focus_quality, created_at, closed_at
			FROM blocks WHERE project_id = ?
			ORDER BY date, block_num`, projectID)
		if err != nil {
			return err
		}
		defer rows.Close()

		n := 0
		for rows.Next() {
			var id, blockNum int
			var date, outcome string
			var focus sql.NullFloat64
			var createdAt string
			var closedAt sql.NullString
			if err := rows.Scan(&id, &date, &blockNum, &outcome, &focus, &createdAt, &closedAt); err != nil {
				return err
			}
			status := "open"
			if closedAt.Valid {
				status = "closed"
			}
			focusStr := "-"
			if focus.Valid {
				focusStr = strconv.FormatFloat(focus.Float64, 'f', 1, 64)
			}
			lengthStr := "-"
			if closedAt.Valid {
				if ct, err1 := util.ParseTimestamp(createdAt); err1 == nil {
					if ct2, err2 := util.ParseTimestamp(closedAt.String); err2 == nil {
						lengthStr = util.FormatDuration(ct2.Sub(ct))
					}
				}
			}
			fmt.Printf("id=%-4d %s #%-2d [%-6s] len:%-6s focus:%-2s %s\n", id, util.DateOnly(date), blockNum, status, lengthStr, focusStr, outcome)
			n++
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if n == 0 {
			fmt.Printf("No blocks found for project %q.\n", projectName)
		}
		return nil
	},
}

var blockListCmd = &cobra.Command{
	Use:   "list",
	Short: "List blocks, optionally filtered by date range or project",
	RunE: func(cmd *cobra.Command, args []string) error {
		query := `
			SELECT b.id, b.date, b.block_num, p.name, b.outcome, b.focus_quality, b.created_at, b.closed_at
			FROM blocks b LEFT JOIN projects p ON p.id = b.project_id
			WHERE 1=1`
		var params []any

		if blockFrom != "" {
			if _, err := time.Parse("2006-01-02", blockFrom); err != nil {
				return fmt.Errorf("invalid --from %q, expected YYYY-MM-DD", blockFrom)
			}
			query += " AND b.date >= ?"
			params = append(params, blockFrom)
		}
		if blockTo != "" {
			if _, err := time.Parse("2006-01-02", blockTo); err != nil {
				return fmt.Errorf("invalid --to %q, expected YYYY-MM-DD", blockTo)
			}
			query += " AND b.date <= ?"
			params = append(params, blockTo)
		}
		if blockProject != "" {
			query += " AND p.name = ?"
			params = append(params, blockProject)
		}
		query += " ORDER BY b.date, b.block_num"

		rows, err := conn.Query(query, params...)
		if err != nil {
			return err
		}
		defer rows.Close()

		n := 0
		for rows.Next() {
			var id, blockNum int
			var date, outcome string
			var project sql.NullString
			var focus sql.NullFloat64
			var createdAt string
			var closedAt sql.NullString
			if err := rows.Scan(&id, &date, &blockNum, &project, &outcome, &focus, &createdAt, &closedAt); err != nil {
				return err
			}
			status := "open"
			if closedAt.Valid {
				status = "closed"
			}
			focusStr := "-"
			if focus.Valid {
				focusStr = strconv.FormatFloat(focus.Float64, 'f', 1, 64)
			}
			proj := "-"
			if project.Valid {
				proj = project.String
			}
			lengthStr := "-"
			if closedAt.Valid {
				if ct, err1 := util.ParseTimestamp(createdAt); err1 == nil {
					if ct2, err2 := util.ParseTimestamp(closedAt.String); err2 == nil {
						lengthStr = util.FormatDuration(ct2.Sub(ct))
					}
				}
			}
			fmt.Printf("id=%-4d %s #%-2d [%-6s] proj:%-10s len:%-6s focus:%-2s %s\n", id, util.DateOnly(date), blockNum, status, proj, lengthStr, focusStr, outcome)
			n++
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if n == 0 {
			fmt.Println("No blocks found for that filter.")
		}
		return nil
	},
}

var blockShowCmd = &cobra.Command{
	Use:   "show <id>",
	Short: "Show full detail for a single block",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		id, err := strconv.Atoi(args[0])
		if err != nil {
			return fmt.Errorf("block id must be an integer, got %q", args[0])
		}

		d, err := st.BlockDetail(int64(id))
		if err == sql.ErrNoRows {
			return fmt.Errorf("no block with id %d", id)
		}
		if err != nil {
			return err
		}

		printField := func(label string, v sql.NullString) {
			fmt.Printf("%-16s %s\n", label+":", util.NullOr(v))
		}

		fmt.Printf("Block #%d (id=%d) — %s (%s)\n", d.BlockNum, id, util.DateOnly(d.Date), d.Day)
		fmt.Printf("%-16s %s\n", "Project:", d.Project)
		fmt.Printf("%-16s %s\n", "Outcome:", util.NullOr(d.Outcome))
		fmt.Printf("%-16s %s\n", "Context reload:", util.NullOr(d.ContextReload))
		printField("Deliverable", d.Deliverable)
		printField("Done", d.DoneNotes)
		printField("Not done", d.NotDoneNotes)
		printField("Next step", d.NextStep)
		printField("Files/links", d.FilesLinks)
		printField("Note", d.Notes)
		focusStr := "-"
		if d.FocusQuality.Valid {
			focusStr = strconv.FormatFloat(d.FocusQuality.Float64, 'f', 1, 64)
		}
		fmt.Printf("%-16s %s\n", "Focus quality:", focusStr)
		printField("Tweak", d.Tweak)
		status := "open"
		if d.ClosedAt.Valid {
			closedDisplay := util.FormatLocalTimestamp(d.ClosedAt.String, util.DateTimeLayout)
			status = "closed at " + closedDisplay
		}
		durationStr := "-"
		if d.ClosedAt.Valid {
			ct, err1 := util.ParseTimestamp(d.CreatedAt)
			ct2, err2 := util.ParseTimestamp(d.ClosedAt.String)
			if err1 == nil && err2 == nil {
				durationStr = util.FormatDuration(ct2.Sub(ct))
			}
		}
		fmt.Printf("%-16s %s\n", "Duration:", durationStr)
		fmt.Printf("%-16s %s\n", "Status:", status)
		createdDisplay := util.FormatLocalTimestamp(d.CreatedAt, util.DateTimeLayout)
		fmt.Printf("%-16s %s\n", "Created:", createdDisplay)
		return nil
	},
}

func init() {
	blockListCmd.Flags().StringVar(&blockFrom, "from", "", "only show blocks on/after this date (YYYY-MM-DD)")
	blockListCmd.Flags().StringVar(&blockTo, "to", "", "only show blocks on/before this date (YYYY-MM-DD)")
	blockListCmd.Flags().StringVar(&blockProject, "project", "", "only show blocks for this project name")

	blockCmd.AddCommand(blockListCmd, blockShowCmd, blockReassignCmd, blockForCmd, blockUpdateCmd)
	rootCmd.AddCommand(blockCmd)
}
