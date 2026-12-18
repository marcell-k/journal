package store

import (
	"database/sql"
	"fmt"
)

// Store is the shared data-access layer used by both the CLI and the TUI.
type Store struct {
	DB *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{DB: db}
}

// BlockStillOpenError is returned when starting a block while another is open.
type BlockStillOpenError struct {
	ID int64
}

func (e *BlockStillOpenError) Error() string {
	return fmt.Sprintf("block id=%d is still open — run 'journal close' first", e.ID)
}

// ProjectInUseError is returned when deleting a project that still has blocks.
type ProjectInUseError struct {
	Name  string
	Count int
}

func (e *ProjectInUseError) Error() string {
	return fmt.Sprintf("project %q has %d block(s) logged against it — rename it instead, or reassign those blocks first", e.Name, e.Count)
}
