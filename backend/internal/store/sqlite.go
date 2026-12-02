package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

// SQLite is a single-writer store.Engine over embedded SQLite (WAL via schema
// pragmas). MaxOpenConns is 1: the backend does not pool writers.
type SQLite struct {
	db *sql.DB
}

// OpenSQLiteFile opens path with foreign_keys and busy_timeout pragmas pinned at
// open time. An empty path selects an ephemeral :memory: database (tests only).
func OpenSQLiteFile(path string) (*SQLite, error) {
	if path == "" {
		return OpenSQLite(":memory:")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("store: sqlite path: %w", err)
	}
	slash := filepath.ToSlash(abs)
	// modernc on Windows needs a leading slash before the drive letter (file:/C:/...).
	if len(slash) >= 2 && slash[1] == ':' {
		slash = "/" + slash
	}
	dsn := "file:" + slash + "?" + strings.Join([]string{
		"cache=shared",
		"mode=rwc",
		"_pragma=foreign_keys(1)",
		"_pragma=busy_timeout(5000)",
	}, "&")
	return OpenSQLite(dsn)
}

// OpenSQLite opens a database/sql pool with the modernc.org/sqlite driver.
func OpenSQLite(dsn string) (*SQLite, error) {
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("store: open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("store: ping sqlite: %w", err)
	}
	if _, err := db.ExecContext(context.Background(), "PRAGMA foreign_keys = ON"); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("store: foreign_keys: %w", err)
	}
	return &SQLite{db: db}, nil
}

// Close releases the database.
func (s *SQLite) Close() error { return s.db.Close() }

// DB exposes the pool for integration tests that need direct sql access.
func (s *SQLite) DB() *sql.DB { return s.db }

// Exec implements Engine.
func (s *SQLite) Exec(ctx context.Context, query string, args ...any) (Result, error) {
	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return sqlResult{res}, nil
}

// Query implements Engine.
func (s *SQLite) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return sqlRows{rows}, nil
}

// QueryRow implements Engine.
func (s *SQLite) QueryRow(ctx context.Context, query string, args ...any) Row {
	return sqlRow{row: s.db.QueryRowContext(ctx, query, args...)}
}

// BeginTx implements Engine with BEGIN IMMEDIATE on a dedicated connection.
func (s *SQLite) BeginTx(ctx context.Context) (Tx, error) {
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return nil, fmt.Errorf("store: acquire conn: %w", err)
	}
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("store: begin immediate: %w", err)
	}
	return &sqliteTx{conn: conn}, nil
}

type sqliteTx struct {
	conn *sql.Conn
	done bool
}

func (t *sqliteTx) Exec(ctx context.Context, query string, args ...any) (Result, error) {
	res, err := t.conn.ExecContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return sqlResult{res}, nil
}

func (t *sqliteTx) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := t.conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return sqlRows{rows}, nil
}

func (t *sqliteTx) QueryRow(ctx context.Context, query string, args ...any) Row {
	return sqlRow{row: t.conn.QueryRowContext(ctx, query, args...)}
}

func (t *sqliteTx) Commit() error {
	if t.done {
		return errors.New("store: commit on finished transaction")
	}
	t.done = true
	_, err := t.conn.ExecContext(context.Background(), "COMMIT")
	_ = t.conn.Close()
	return err
}

func (t *sqliteTx) Rollback() error {
	if t.done {
		return nil
	}
	t.done = true
	_, err := t.conn.ExecContext(context.Background(), "ROLLBACK")
	_ = t.conn.Close()
	return err
}

type sqlResult struct{ r sql.Result }

func (s sqlResult) RowsAffected() (int64, error) { return s.r.RowsAffected() }
func (s sqlResult) LastInsertId() (int64, error)  { return s.r.LastInsertId() }

type sqlRows struct{ *sql.Rows }

type sqlRow struct{ row *sql.Row }

func (r sqlRow) Scan(dest ...any) error { return r.row.Scan(dest...) }