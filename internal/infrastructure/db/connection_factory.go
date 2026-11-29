package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type ConnectionOptions struct {
	ProjectRootPath   string
	MedeDirectoryName string
	DatabaseFileName  string
	InMemory          bool
}

type SqliteConnectionFactory struct {
	opts ConnectionOptions
}

func NewSqliteConnectionFactory(opts ConnectionOptions) *SqliteConnectionFactory {
	if opts.ProjectRootPath == "" {
		if cwd, err := os.Getwd(); err == nil {
			opts.ProjectRootPath = cwd
		}
	}
	if opts.MedeDirectoryName == "" {
		opts.MedeDirectoryName = ".mede"
	}
	if opts.DatabaseFileName == "" {
		opts.DatabaseFileName = "mede.db"
	}
	return &SqliteConnectionFactory{opts: opts}
}

func (f *SqliteConnectionFactory) Open() (*sql.DB, error) {
	dsn := ":memory:"
	if !f.opts.InMemory {
		medeDir := filepath.Join(f.opts.ProjectRootPath, f.opts.MedeDirectoryName)
		if err := os.MkdirAll(medeDir, 0o755); err != nil {
			return nil, fmt.Errorf("create .mede directory: %w", err)
		}
		dsn = filepath.Join(medeDir, f.opts.DatabaseFileName)
	}

	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Single writer pool prevents SQLITE_BUSY within the same process while WAL
	// allows concurrent CLI/MCP processes to read/write safely.
	conn.SetMaxOpenConns(1)

	if _, err := conn.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("set foreign_keys pragma: %w", err)
	}
	if _, err := conn.Exec("PRAGMA busy_timeout = 5000;"); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("set busy_timeout pragma: %w", err)
	}
	if !f.opts.InMemory {
		if _, err := conn.Exec("PRAGMA journal_mode = WAL;"); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("set WAL journal_mode: %w", err)
		}
	}

	if err := runMigrations(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return conn, nil
}

func runMigrations(conn *sql.DB) error {
	var currentVersion int
	if err := conn.QueryRow("PRAGMA user_version;").Scan(&currentVersion); err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}

	migrations := []struct {
		version int
		sql     string
	}{
		{1, initialSchemaSQL},
		{2, operationalEventSchemaSQL},
		{3, cycleNumberMigrationSQL},
	}

	for _, m := range migrations {
		if m.version <= currentVersion {
			continue
		}
		tx, err := conn.Begin()
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", m.version, err)
		}
		if _, err := tx.Exec(m.sql); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("apply migration %d: %w", m.version, err)
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d;", m.version)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("update user_version %d: %w", m.version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", m.version, err)
		}
	}

	return nil
}
