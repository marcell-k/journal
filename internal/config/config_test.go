package config

import (
	"os"
	"path/filepath"
	"testing"
	_ "time/tzdata"
)

func clearEnv(t *testing.T) {
	t.Helper()
	t.Setenv("JOURNAL_CONFIG", "")
	t.Setenv("JOURNAL_TZ", "")
	t.Setenv("JOURNAL_DB", "")
	t.Setenv("JOURNAL_NOTES_DIR", "")
	t.Setenv("JOURNAL_EDITOR", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
}

func TestLoadDefaults(t *testing.T) {
	clearEnv(t)
	t.Setenv("HOME", t.TempDir())

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load defaults: %v", err)
	}
	if cfg.Timezone != DefaultTimezone || cfg.DBPath != DefaultDBPath() ||
		cfg.NotesDir != DefaultNotesDir() || cfg.Editor != DefaultEditor {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if !filepath.IsAbs(cfg.DBPath) {
		t.Fatalf("default db_path should be absolute: %q", cfg.DBPath)
	}
}

func TestLoadFileAndEnvOverrides(t *testing.T) {
	clearEnv(t)
	path := filepath.Join(t.TempDir(), "config.json")
	content := `{
		"timezone": "America/New_York",
		"db_path": "~/data/journal.db",
		"notes_dir": "~/notes",
		"editor": "code --wait"
	}`
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JOURNAL_CONFIG", path)
	t.Setenv("HOME", "/home/tester")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	if cfg.Timezone != "America/New_York" {
		t.Fatalf("timezone = %q", cfg.Timezone)
	}
	if cfg.DBPath != filepath.Join("/home/tester", "data/journal.db") {
		t.Fatalf("db_path = %q", cfg.DBPath)
	}
	if cfg.NotesDir != filepath.Join("/home/tester", "notes") {
		t.Fatalf("notes_dir = %q", cfg.NotesDir)
	}
	if cfg.Editor != "code --wait" {
		t.Fatalf("editor = %q", cfg.Editor)
	}

	t.Setenv("JOURNAL_TZ", "Asia/Tokyo")
	t.Setenv("JOURNAL_DB", "/tmp/other.db")
	t.Setenv("JOURNAL_NOTES_DIR", "/tmp/notes")
	t.Setenv("JOURNAL_EDITOR", "vim")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("load with env: %v", err)
	}
	if cfg.Timezone != "Asia/Tokyo" || cfg.DBPath != "/tmp/other.db" ||
		cfg.NotesDir != "/tmp/notes" || cfg.Editor != "vim" {
		t.Fatalf("env overrides not applied: %+v", cfg)
	}
}

func TestLoadErrors(t *testing.T) {
	clearEnv(t)
	t.Setenv("HOME", t.TempDir())

	t.Setenv("JOURNAL_CONFIG", filepath.Join(t.TempDir(), "missing.json"))
	if _, err := Load(); err == nil {
		t.Fatal("explicit missing config should error")
	}

	path := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(path, []byte(`{"timezone":`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JOURNAL_CONFIG", path)
	if _, err := Load(); err == nil {
		t.Fatal("malformed config should error")
	}

	badTZ := filepath.Join(t.TempDir(), "tz.json")
	if err := os.WriteFile(badTZ, []byte(`{"timezone":"Not/AZone"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JOURNAL_CONFIG", badTZ)
	if _, err := Load(); err == nil {
		t.Fatal("invalid timezone should error")
	}

	t.Setenv("JOURNAL_CONFIG", "")
	t.Setenv("JOURNAL_TZ", "Not/AZone")
	if _, err := Load(); err == nil {
		t.Fatal("invalid JOURNAL_TZ should error")
	}
}
