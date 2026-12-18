package store

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/marcell-k/journal-tui/internal/util"
)

type OpenBlock struct {
	ID        int64
	BlockNum  int
	Outcome   string
	Project   string
	BlockType string
	CreatedAt string
}

type BlockDetail struct {
	ID            int64
	Date          string
	BlockNum      int
	Day           string
	Project       string
	Outcome       sql.NullString
	ContextReload sql.NullString
	Deliverable   sql.NullString
	DoneNotes     sql.NullString
	NotDoneNotes  sql.NullString
	NextStep      sql.NullString
	FilesLinks    sql.NullString
	FocusQuality  sql.NullFloat64
	BlockType     string
	Tweak         sql.NullString
	CreatedAt     string
	ClosedAt      sql.NullString
}

type BlockUpdate struct {
	Outcome       *string
	ContextReload *string
	Deliverable   *string
	DoneNotes     *string
	NotDoneNotes  *string
	NextStep      *string
	FilesLinks    *string
	Tweak         *string
}

type BlockAppend struct {
	DoneNotes   string
	Deliverable string
	FilesLinks  string
}

type CloseBlockInput struct {
	DoneNotes    string
	NotDoneNotes string
	NextStep     string
	FilesLinks   string
	Focus        float64
	Tweak        string
}

func (s *Store) OpenBlock() (*OpenBlock, error) {
	var ob OpenBlock
	var project, outcome sql.NullString
	err := s.DB.QueryRow(`
		SELECT b.id, b.block_num, b.outcome, p.name, b.block_type, CAST(b.created_at AS TEXT)
		FROM blocks b LEFT JOIN projects p ON p.id = b.project_id
		WHERE b.closed_at IS NULL
		ORDER BY b.id DESC LIMIT 1`,
	).Scan(&ob.ID, &ob.BlockNum, &outcome, &project, &ob.BlockType, &ob.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	ob.Outcome = outcome.String
	ob.Project = "-"
	if project.Valid {
		ob.Project = project.String
	}
	return &ob, nil
}

func (s *Store) StartBlock(projectID int64, outcome, contextReload string, now time.Time) (int64, int, error) {
	if now.IsZero() {
		now = util.Now()
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	var openID int64
	err = tx.QueryRow(`SELECT id FROM blocks WHERE closed_at IS NULL ORDER BY id DESC LIMIT 1`).Scan(&openID)
	if err == nil {
		return 0, 0, &BlockStillOpenError{ID: openID}
	}
	if err != sql.ErrNoRows {
		return 0, 0, err
	}

	date, day := util.DayOf(now)
	nextNum, err := nextBlockNum(tx, date)
	if err != nil {
		return 0, 0, err
	}
	res, err := tx.Exec(
		`INSERT INTO blocks (date, block_num, day, project_id, outcome, context_reload, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		date, nextNum, day, projectID, outcome, contextReload,
		now.UTC().Format(util.TimestampLayout),
	)
	if err != nil {
		return 0, 0, err
	}
	id, _ := res.LastInsertId()
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return id, nextNum, nil
}

func (s *Store) LogShallowBlock(projectID int64, outcome, description string, hours float64, end time.Time) (int64, int, error) {
	if hours <= 0 || hours > 24 {
		return 0, 0, fmt.Errorf("hours must be between 0 and 24")
	}
	if end.IsZero() {
		end = util.Now()
	}
	start := end.Add(-time.Duration(hours * float64(time.Hour)))
	date, day := util.DayOf(start)

	tx, err := s.DB.Begin()
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback()

	nextNum, err := nextBlockNum(tx, date)
	if err != nil {
		return 0, 0, err
	}
	res, err := tx.Exec(
		`INSERT INTO blocks (date, block_num, day, project_id, outcome, done_notes, block_type, created_at, closed_at)
		 VALUES (?, ?, ?, ?, ?, ?, 'shallow', ?, ?)`,
		date, nextNum, day, projectID, outcome, description,
		start.UTC().Format(util.TimestampLayout), end.UTC().Format(util.TimestampLayout),
	)
	if err != nil {
		return 0, 0, err
	}
	id, _ := res.LastInsertId()
	if err := tx.Commit(); err != nil {
		return 0, 0, err
	}
	return id, nextNum, nil
}

func nextBlockNum(tx *sql.Tx, date string) (int, error) {
	var nextNum int
	err := tx.QueryRow(
		`SELECT COALESCE(MAX(block_num), 0) + 1 FROM blocks WHERE date = ?`, date,
	).Scan(&nextNum)
	return nextNum, err
}

func (s *Store) CloseBlock(id int64, in CloseBlockInput) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(
		`UPDATE blocks
		 SET done_notes = ?, not_done_notes = ?, next_step = ?,
		     focus_quality = ?, tweak = ?,
		     closed_at = CURRENT_TIMESTAMP
		 WHERE id = ?`,
		in.DoneNotes, in.NotDoneNotes, in.NextStep,
		in.Focus, in.Tweak, id,
	)
	if err != nil {
		return err
	}
	if in.FilesLinks != "" {
		if err := appendField(tx, id, "files_links", in.FilesLinks); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) AppendBlockFields(id int64, in BlockAppend) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if in.DoneNotes != "" {
		if err := appendField(tx, id, "done_notes", in.DoneNotes); err != nil {
			return err
		}
	}
	if in.Deliverable != "" {
		if err := appendField(tx, id, "deliverable", in.Deliverable); err != nil {
			return err
		}
	}
	if in.FilesLinks != "" {
		if err := appendField(tx, id, "files_links", in.FilesLinks); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func appendField(tx *sql.Tx, id int64, field, value string) error {
	// field is restricted to known column names by the callers above.
	_, err := tx.Exec(
		`UPDATE blocks SET `+field+` = CASE
			WHEN `+field+` IS NULL OR `+field+` = '' THEN ?
			ELSE `+field+` || ' | ' || ?
		 END WHERE id = ?`,
		value, value, id,
	)
	return err
}

func (s *Store) UpdateBlockFields(id int64, u BlockUpdate) error {
	var sets []string
	var args []any
	add := func(col string, val *string) {
		if val != nil {
			sets = append(sets, col+" = ?")
			args = append(args, *val)
		}
	}
	add("outcome", u.Outcome)
	add("context_reload", u.ContextReload)
	add("deliverable", u.Deliverable)
	add("done_notes", u.DoneNotes)
	add("not_done_notes", u.NotDoneNotes)
	add("next_step", u.NextStep)
	add("files_links", u.FilesLinks)
	add("tweak", u.Tweak)
	if len(sets) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := s.DB.Exec(`UPDATE blocks SET `+strings.Join(sets, ", ")+` WHERE id = ?`, args...)
	return err
}

// UpdateShallowBlock updates the text fields of a shallow block and, when
// hours is non-nil, recalculates its closed_at from created_at.
func (s *Store) UpdateShallowBlock(id int64, outcome, description string, hours *float64) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(
		`UPDATE blocks SET outcome = ?, done_notes = ? WHERE id = ?`,
		outcome, description, id,
	); err != nil {
		return err
	}
	if hours != nil {
		if _, err := tx.Exec(
			`UPDATE blocks SET closed_at = datetime(created_at, ?) WHERE id = ?`,
			fmt.Sprintf("+%g hours", *hours), id,
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) SetBlockHours(id int64, hours float64) error {
	_, err := s.DB.Exec(
		`UPDATE blocks SET closed_at = datetime(created_at, ?) WHERE id = ?`,
		fmt.Sprintf("+%g hours", hours), id,
	)
	return err
}

func (s *Store) BlockDetail(id int64) (*BlockDetail, error) {
	var d BlockDetail
	var project sql.NullString
	err := s.DB.QueryRow(`
		SELECT b.id, CAST(b.date AS TEXT), b.block_num, b.day, p.name, b.outcome,
		       b.context_reload, b.deliverable, b.done_notes, b.not_done_notes,
		       b.next_step, b.files_links, b.focus_quality, b.block_type, b.tweak,
		       CAST(b.created_at AS TEXT), CAST(b.closed_at AS TEXT)
		FROM blocks b LEFT JOIN projects p ON p.id = b.project_id
		WHERE b.id = ?`, id,
	).Scan(
		&d.ID, &d.Date, &d.BlockNum, &d.Day, &project, &d.Outcome,
		&d.ContextReload, &d.Deliverable, &d.DoneNotes, &d.NotDoneNotes,
		&d.NextStep, &d.FilesLinks, &d.FocusQuality, &d.BlockType, &d.Tweak,
		&d.CreatedAt, &d.ClosedAt,
	)
	if err != nil {
		return nil, err
	}
	d.Project = "-"
	if project.Valid {
		d.Project = project.String
	}
	return &d, nil
}

func (s *Store) ReassignBlock(blockID, projectID int64) (string, error) {
	var name string
	err := s.DB.QueryRow(`SELECT name FROM projects WHERE id = ?`, projectID).Scan(&name)
	if err == sql.ErrNoRows {
		return "", fmt.Errorf("no project with id %d — run 'journal project list'", projectID)
	}
	if err != nil {
		return "", err
	}
	res, err := s.DB.Exec(`UPDATE blocks SET project_id = ? WHERE id = ?`, projectID, blockID)
	if err != nil {
		return "", err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return "", fmt.Errorf("no block with id %d", blockID)
	}
	return name, nil
}

func (s *Store) DeleteBlock(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM blocks WHERE id = ?`, id)
	return err
}
