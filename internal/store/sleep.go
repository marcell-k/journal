package store

import (
	"database/sql"
	"fmt"
)

type Checkin struct {
	Date         string
	SleepHours   float64
	SleepQuality float64
	Feel         float64
	Water        *float64
	Notes        string
	HasNotes     bool
	CreatedAt    string
}

type CheckinInput struct {
	Date             string
	SleepHours       float64
	SleepQuality     float64
	Feel             float64
	Water            *float64
	Notes            string
	KeepNotesOnEmpty bool
}

func (s *Store) SaveCheckin(in CheckinInput) error {
	notesUpdate := "excluded.notes"
	if in.KeepNotesOnEmpty {
		notesUpdate = "CASE WHEN excluded.notes = '' THEN daily_checkin.notes ELSE excluded.notes END"
	}
	_, err := s.DB.Exec(fmt.Sprintf(`
		INSERT INTO daily_checkin (date, sleep_hours, sleep_quality, feel, water_intake, notes)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(date) DO UPDATE SET
			sleep_hours = excluded.sleep_hours,
			sleep_quality = excluded.sleep_quality,
			feel = excluded.feel,
			water_intake = excluded.water_intake,
			notes = %s`, notesUpdate),
		in.Date, in.SleepHours, in.SleepQuality, in.Feel, in.Water, in.Notes,
	)
	return err
}

func (s *Store) CheckinsSince(since string) ([]Checkin, error) {
	rows, err := s.DB.Query(`
		SELECT CAST(date AS TEXT), sleep_hours, sleep_quality, feel, water_intake, notes,
		       CAST(created_at AS TEXT)
		FROM daily_checkin WHERE date >= ? ORDER BY date DESC`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Checkin
	for rows.Next() {
		var c Checkin
		var hours, quality, feel, water sql.NullFloat64
		var notes sql.NullString
		if err := rows.Scan(&c.Date, &hours, &quality, &feel, &water, &notes, &c.CreatedAt); err != nil {
			return nil, err
		}
		c.SleepHours = hours.Float64
		c.SleepQuality = quality.Float64
		c.Feel = feel.Float64
		if water.Valid {
			v := water.Float64
			c.Water = &v
		}
		if notes.Valid {
			c.Notes = notes.String
			c.HasNotes = true
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) DeleteCheckin(date string) error {
	_, err := s.DB.Exec(`DELETE FROM daily_checkin WHERE date = ?`, date)
	return err
}
