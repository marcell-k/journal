package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	DefaultTimezone = "Europe/Berlin"
	DefaultDBPath   = "./journal.db"
	DefaultNotesDir = "notes"
	DefaultEditor   = "nvim"
)

// Config holds user-configurable settings. Values come from (in order of
// precedence): built-in defaults, the config file, then environment overrides.
type Config struct {
	Timezone string `json:"timezone"`
	DBPath   string `json:"db_path"`
	NotesDir string `json:"notes_dir"`
	Editor   string `json:"editor"`
}

func defaultConfig() Config {
	return Config{
		Timezone: DefaultTimezone,
		DBPath:   DefaultDBPath,
		NotesDir: DefaultNotesDir,
		Editor:   DefaultEditor,
	}
}

// DefaultPath returns the config file location: $JOURNAL_CONFIG when set,
// otherwise <user config dir>/journal/config.json.
func DefaultPath() (string, error) {
	if p := strings.TrimSpace(os.Getenv("JOURNAL_CONFIG")); p != "" {
		return expandHome(p), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("locate user config dir: %w", err)
	}
	return filepath.Join(dir, "journal", "config.json"), nil
}

// Load reads the config file if it exists, applies environment overrides, and
// validates the result. A missing default config file is fine; an explicitly
// configured missing/invalid file is an error.
func Load() (Config, error) {
	cfg := defaultConfig()

	path, err := DefaultPath()
	if err != nil {
		return Config{}, err
	}
	explicit := strings.TrimSpace(os.Getenv("JOURNAL_CONFIG")) != ""
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) || explicit {
			return Config{}, fmt.Errorf("read config %s: %w", path, err)
		}
	} else if strings.TrimSpace(string(data)) != "" {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("parse config %s: %w", path, err)
		}
	}

	// Empty fields in the file fall back to defaults.
	if cfg.Timezone == "" {
		cfg.Timezone = DefaultTimezone
	}
	if cfg.DBPath == "" {
		cfg.DBPath = DefaultDBPath
	}
	if cfg.NotesDir == "" {
		cfg.NotesDir = DefaultNotesDir
	}
	if cfg.Editor == "" {
		cfg.Editor = DefaultEditor
	}

	applyEnv(&cfg)

	cfg.DBPath = expandHome(cfg.DBPath)
	cfg.NotesDir = expandHome(cfg.NotesDir)

	if _, err := time.LoadLocation(cfg.Timezone); err != nil {
		return Config{}, fmt.Errorf("invalid timezone %q: %w", cfg.Timezone, err)
	}
	return cfg, nil
}

func applyEnv(cfg *Config) {
	if v := strings.TrimSpace(os.Getenv("JOURNAL_TZ")); v != "" {
		cfg.Timezone = v
	}
	if v := strings.TrimSpace(os.Getenv("JOURNAL_DB")); v != "" {
		cfg.DBPath = v
	}
	if v := strings.TrimSpace(os.Getenv("JOURNAL_NOTES_DIR")); v != "" {
		cfg.NotesDir = v
	}
	if v := strings.TrimSpace(os.Getenv("JOURNAL_EDITOR")); v != "" {
		cfg.Editor = v
	}
}

func expandHome(p string) string {
	if p != "~" && !strings.HasPrefix(p, "~/") {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return p
	}
	if p == "~" {
		return home
	}
	return filepath.Join(home, p[2:])
}
