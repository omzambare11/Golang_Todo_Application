package shared

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/valkey-io/valkey-go"
	_ "modernc.org/sqlite" // SQLite driver
)

// OpenDB opens the SQLite file and creates the tables.
func OpenDB(path, schema string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite allows one writer at a time
	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("create tables: %w", err)
	}
	return db, nil
}

// OpenValkey connects to Valkey.
func OpenValkey(addr string) (valkey.Client, error) {
	return valkey.NewClient(valkey.ClientOption{
		InitAddress:  []string{addr},
		DisableCache: true, // we don't use client-side caching
		DisableRetry: true, // fail fast when Valkey is down
	})
}

// Env reads a setting, or returns the default value.
func Env(name, defaultValue string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return defaultValue
}
