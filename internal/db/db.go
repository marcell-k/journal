package db

import (
	"database/sql"
	_ "embed"
	"strings"

	"github.com/marcell-k/journal-tui/internal/util"

	_ "github.com/glebarez/go-sqlite"
)

//go:embed schema.sql
var schemaSQL string

// Open connects to the sqlite file at path and ensures tables exist.
func Open(path string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := conn.Exec(`PRAGMA foreign_keys = ON;`); err != nil {
		conn.Close()
		return nil, err
	}
	if _, err := conn.Exec(schemaSQL); err != nil {
		conn.Close()
		return nil, err
	}
	if err := migrate(conn); err != nil {
		conn.Close()
		return nil, err
	}
	return conn, nil
}

func migrate(conn *sql.DB) error {
	if _, err := conn.Exec(`ALTER TABLE daily_checkin ADD COLUMN water_intake REAL`); err != nil {
		if !strings.Contains(err.Error(), "duplicate column name") {
			return err
		}
	}
	if _, err := conn.Exec(`ALTER TABLE blocks ADD COLUMN block_type TEXT NOT NULL DEFAULT 'deep'`); err != nil {
		if !strings.Contains(err.Error(), "duplicate column name") {
			return err
		}
	}
	if _, err := conn.Exec(`ALTER TABLE weekly_goals ADD COLUMN sort_order INTEGER`); err != nil {
		if !strings.Contains(err.Error(), "duplicate column name") {
			return err
		}
	}
	if _, err := conn.Exec(`UPDATE weekly_goals SET sort_order = id WHERE sort_order IS NULL`); err != nil {
		return err
	}
	return refileBlocksByStartDay(conn)
}

// refileBlocksByStartDay moves blocks whose stored date/day doesn't match the
// day they actually started (created_at) to the correct day. Older shallow
// blocks were filed under the day they ended. Blocks keep their number when
// it's free on the target day, otherwise they get the next one.
func refileBlocksByStartDay(conn *sql.DB) error {
	rows, err := conn.Query(`SELECT id, substr(date, 1, 10), block_num, day, created_at FROM blocks ORDER BY id`)
	if err != nil {
		return err
	}

	type blockFix struct {
		id       int
		oldDate  string
		blockNum int
		date     string
		day      string
	}
	var fixes []blockFix
	for rows.Next() {
		var f blockFix
		var createdAt string
		if err := rows.Scan(&f.id, &f.oldDate, &f.blockNum, &f.day, &createdAt); err != nil {
			rows.Close()
			return err
		}
		t, err := util.ParseTimestamp(createdAt)
		if err != nil {
			continue
		}
		date, day := util.DayOf(t)
		if date != f.oldDate || day != f.day {
			f.date, f.day = date, day
			fixes = append(fixes, f)
		}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for _, f := range fixes {
		num := f.blockNum
		if f.date != f.oldDate {
			var taken int
			if err := conn.QueryRow(
				`SELECT COUNT(*) FROM blocks WHERE date = ? AND block_num = ? AND id <> ?`,
				f.date, num, f.id,
			).Scan(&taken); err != nil {
				return err
			}
			if taken > 0 {
				if err := conn.QueryRow(
					`SELECT COALESCE(MAX(block_num), 0) + 1 FROM blocks WHERE date = ?`,
					f.date,
				).Scan(&num); err != nil {
					return err
				}
			}
		}
		if _, err := conn.Exec(
			`UPDATE blocks SET date = ?, block_num = ?, day = ? WHERE id = ?`,
			f.date, num, f.day, f.id,
		); err != nil {
			return err
		}
	}
	return nil
}
