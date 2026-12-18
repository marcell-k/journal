package store

import (
	"database/sql"
	"fmt"
)

type Goal struct {
	ID        int64
	WeekStart string
	Day       string
	Goal      string
	Done      bool
	CreatedAt string
	SortOrder int64
}

func (s *Store) GoalsForWeek(weekStart string) ([]Goal, error) {
	rows, err := s.DB.Query(`
		SELECT id, CAST(week_start AS TEXT), day, goal, done, CAST(created_at AS TEXT),
		       COALESCE(sort_order, id)
		FROM weekly_goals
		WHERE week_start = ?
		ORDER BY COALESCE(sort_order, id)`, weekStart)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Goal
	for rows.Next() {
		var g Goal
		if err := rows.Scan(&g.ID, &g.WeekStart, &g.Day, &g.Goal, &g.Done, &g.CreatedAt, &g.SortOrder); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Store) FirstGoalWeekStart() (string, error) {
	var ws sql.NullString
	if err := s.DB.QueryRow(`SELECT MIN(week_start) FROM weekly_goals`).Scan(&ws); err != nil {
		return "", err
	}
	if !ws.Valid {
		return "", nil
	}
	return ws.String, nil
}

func (s *Store) AddGoal(weekStart, day, text string) (int64, error) {
	res, err := s.DB.Exec(
		`INSERT INTO weekly_goals (week_start, day, goal) VALUES (?, ?, ?)`,
		weekStart, day, text,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) EditGoal(id int64, text string) error {
	_, err := s.DB.Exec(`UPDATE weekly_goals SET goal = ? WHERE id = ?`, text, id)
	return err
}

func (s *Store) SetGoalDone(id int64, done bool) error {
	_, err := s.DB.Exec(`UPDATE weekly_goals SET done = ? WHERE id = ?`, done, id)
	return err
}

func (s *Store) DeleteGoal(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM weekly_goals WHERE id = ?`, id)
	return err
}

// SwapGoalOrder exchanges the sort_order of two goals atomically.
func (s *Store) SwapGoalOrder(idA, orderA, idB, orderB int64) error {
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`UPDATE weekly_goals SET sort_order = ? WHERE id = ?`, orderB, idA); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE weekly_goals SET sort_order = ? WHERE id = ?`, orderA, idB); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

// GoalByNumber resolves a 1-based display number for the given week.
func (s *Store) GoalByNumber(weekStart string, n int) (int64, error) {
	goals, err := s.GoalsForWeek(weekStart)
	if err != nil {
		return 0, err
	}
	if n < 1 || n > len(goals) {
		return 0, fmt.Errorf("no goal #%d this week", n)
	}
	return goals[n-1].ID, nil
}
