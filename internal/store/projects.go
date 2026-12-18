package store

import (
	"database/sql"
	"fmt"
	"strings"
)

type Project struct {
	ID   int64
	Name string
	Hint string
}

func (s *Store) ListProjects() ([]Project, error) {
	rows, err := s.DB.Query(`
		SELECT p.id, p.name,
		       COALESCE(NULLIF(TRIM(b.next_step), ''), b.outcome)
		FROM projects p
		LEFT JOIN blocks b ON b.id = (
			SELECT MAX(id) FROM blocks WHERE project_id = p.id
		)
		ORDER BY p.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Project
	for rows.Next() {
		var p Project
		var hint sql.NullString
		if err := rows.Scan(&p.ID, &p.Name, &hint); err != nil {
			return nil, err
		}
		if hint.Valid {
			p.Hint = hint.String
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) ProjectByID(id int64) (*Project, error) {
	p := Project{ID: id}
	err := s.DB.QueryRow(`SELECT name FROM projects WHERE id = ?`, id).Scan(&p.Name)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no project with id %d", id)
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) ProjectByName(name string) (*Project, error) {
	p := Project{Name: name}
	err := s.DB.QueryRow(`SELECT id FROM projects WHERE name = ?`, name).Scan(&p.ID)
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no project named %q", name)
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Store) AddProject(name string) (bool, error) {
	res, err := s.DB.Exec(`INSERT OR IGNORE INTO projects (name) VALUES (?)`, name)
	if err != nil {
		return false, err
	}
	rows, _ := res.RowsAffected()
	return rows > 0, nil
}

func (s *Store) RenameProject(id int64, newName string) error {
	_, err := s.DB.Exec(`UPDATE projects SET name = ? WHERE id = ?`, newName, id)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return fmt.Errorf("project %q already exists", newName)
		}
		return err
	}
	return nil
}

func (s *Store) ProjectBlockCount(id int64) (int, error) {
	var count int
	err := s.DB.QueryRow(`SELECT COUNT(*) FROM blocks WHERE project_id = ?`, id).Scan(&count)
	return count, err
}

func (s *Store) DeleteProject(id int64) error {
	var name string
	err := s.DB.QueryRow(`SELECT name FROM projects WHERE id = ?`, id).Scan(&name)
	if err == sql.ErrNoRows {
		return fmt.Errorf("no project with id %d", id)
	}
	if err != nil {
		return err
	}
	count, err := s.ProjectBlockCount(id)
	if err != nil {
		return err
	}
	if count > 0 {
		return &ProjectInUseError{Name: name, Count: count}
	}
	_, err = s.DB.Exec(`DELETE FROM projects WHERE id = ?`, id)
	return err
}
