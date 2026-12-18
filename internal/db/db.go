package db

import (
	"database/sql"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "github.com/glebarez/go-sqlite"
)

//go:embed schema.sql
var schemaSQL string

// Open connects to the sqlite file at path, applies pragmas to every pooled
// connection, and ensures the current schema exists.
func Open(path string) (*sql.DB, error) {
	if path != ":memory:" && !strings.HasPrefix(path, "file:") {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, fmt.Errorf("create database directory: %w", err)
		}
	}

	sep := "?"
	if strings.ContainsRune(path, '?') {
		sep = "&"
	}
	// busy_timeout is already defaulted to 5000 by glebarez/go-sqlite, but
	// keep it explicit so the intent survives a driver change.
	dsn := path + sep + "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"

	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, err
	}
	if _, err := conn.Exec(schemaSQL); err != nil {
		var openBlocks int
		if qerr := conn.QueryRow(
			`SELECT COUNT(*) FROM blocks WHERE closed_at IS NULL`,
		).Scan(&openBlocks); qerr == nil && openBlocks > 1 {
			conn.Close()
			return nil, fmt.Errorf(
				"database has %d open blocks; close all but one before upgrading: %w",
				openBlocks, err,
			)
		}
		conn.Close()
		return nil, err
	}
	return conn, nil
}
