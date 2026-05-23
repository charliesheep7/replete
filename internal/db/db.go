package db

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"replete/internal/parser"
)

// Database is the top-level structure of the replete database file.
type Database struct {
	Schema int                  `json:"schema"`
	Apps   map[string]*AppEntry `json:"apps"`
}

// AppEntry is the stored help tree for a single CLI application.
type AppEntry struct {
	AddedAt   time.Time      `json:"addedAt"`
	Tokens    []parser.Token `json:"tokens"`
	UpdatedAt time.Time      `json:"updatedAt"`
	Usage     string         `json:"usage,omitempty"`
	Version   string         `json:"version,omitempty"`
}

// Path returns the platform-appropriate path to the database file.
func Path() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(os.Getenv("APPDATA"), "replete", "db.json")
	}
	dataDir := os.Getenv("XDG_DATA_HOME")
	if dataDir == "" {
		home, _ := os.UserHomeDir()
		dataDir = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dataDir, "replete", "db.json")
}

// Read loads the database from disk. If the file does not exist, an empty
// database is returned.
func Read() (*Database, error) {
	data, err := os.ReadFile(Path())
	if errors.Is(err, os.ErrNotExist) {
		return &Database{Schema: 1, Apps: make(map[string]*AppEntry)}, nil
	}
	if err != nil {
		return nil, err
	}
	var d Database
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, err
	}
	if d.Apps == nil {
		d.Apps = make(map[string]*AppEntry)
	}
	return &d, nil
}

// Write saves the database to disk, creating the parent directory if needed.
func Write(d *Database) error {
	path := Path()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0644)
}
