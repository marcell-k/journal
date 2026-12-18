package db

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func TestPragmasApplyToAllConnections(t *testing.T) {
	conn, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer conn.Close()

	ctx := context.Background()
	c1, err := conn.Conn(ctx)
	if err != nil {
		t.Fatalf("conn 1: %v", err)
	}
	defer c1.Close()
	c2, err := conn.Conn(ctx)
	if err != nil {
		t.Fatalf("conn 2: %v", err)
	}
	defer c2.Close()

	for i, c := range []*sql.Conn{c1, c2} {
		var foreignKeys, busyTimeout int
		if err := c.QueryRowContext(ctx, "PRAGMA foreign_keys").Scan(&foreignKeys); err != nil {
			t.Fatalf("conn %d foreign_keys: %v", i+1, err)
		}
		if err := c.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&busyTimeout); err != nil {
			t.Fatalf("conn %d busy_timeout: %v", i+1, err)
		}
		if foreignKeys != 1 {
			t.Fatalf("conn %d foreign_keys = %d, want 1", i+1, foreignKeys)
		}
		if busyTimeout != 5000 {
			t.Fatalf("conn %d busy_timeout = %d, want 5000", i+1, busyTimeout)
		}
	}
}

func seedOldBlocksDB(t *testing.T, openBlocks int) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "old.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.Exec(`
		CREATE TABLE blocks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			date DATE NOT NULL,
			block_num INTEGER NOT NULL,
			day TEXT NOT NULL,
			closed_at TIMESTAMP
		);
		CREATE UNIQUE INDEX idx_blocks_one_open
			ON blocks(closed_at) WHERE closed_at IS NULL;
	`); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= openBlocks; i++ {
		if _, err := raw.Exec(
			`INSERT INTO blocks (date, block_num, day) VALUES ('2026-12-18', ?, 'Fri')`, i,
		); err != nil {
			t.Fatal(err)
		}
	}
	if err := raw.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOpenMigratesOldOneOpenIndex(t *testing.T) {
	path := seedOldBlocksDB(t, 1)

	conn, err := Open(path)
	if err != nil {
		t.Fatalf("open old db: %v", err)
	}
	defer conn.Close()

	if _, err := conn.Exec(`INSERT INTO blocks (date, block_num, day) VALUES ('2026-12-18', 2, 'Fri')`); err == nil {
		t.Fatal("second open block should violate the migrated unique index")
	}
	var oldIndexes int
	if err := conn.QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_blocks_one_open'`,
	).Scan(&oldIndexes); err != nil {
		t.Fatal(err)
	}
	if oldIndexes != 0 {
		t.Fatal("old broken index should be dropped")
	}
}

func TestOpenReportsMultipleOpenBlocks(t *testing.T) {
	_, err := Open(seedOldBlocksDB(t, 2))
	if err == nil {
		t.Fatal("expected Open to fail with two open blocks")
	}
	if !strings.Contains(err.Error(), "2 open blocks") {
		t.Fatalf("error = %v, want multiple-open-blocks message", err)
	}
}
