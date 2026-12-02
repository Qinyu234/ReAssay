package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// Result is the minimal subset of sql.Result the backend uses.
type Result interface {
	RowsAffected() (int64, error)
	LastInsertId() (int64, error)
}

// Rows is the minimal subset of *sql.Rows the backend uses.
type Rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close() error
	Columns() ([]string, error)
}

// Row is the minimal subset of *sql.Row the backend uses.
type Row interface {
	Scan(dest ...any) error
}

// Tx is a transaction. Implementations MUST have begun it with BEGIN
// IMMEDIATE so the write lock is held for the whole critical section.
type Tx interface {
	Exec(ctx context.Context, query string, args ...any) (Result, error)
	Query(ctx context.Context, query string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) Row
	Commit() error
	Rollback() error
}

// Querier is the SQL surface shared by Engine and Tx. OCC loaders and meta
// reads accept Querier so reassayd can call them inside BEGIN IMMEDIATE.
type Querier interface {
	Exec(ctx context.Context, query string, args ...any) (Result, error)
	Query(ctx context.Context, query string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) Row
}

// Engine is the driver-neutral database surface.
//
// The production binding is a thin adapter over *sql.DB (see README.md; the
// modernc.org/sqlite wiring is the deferred integration step). Nothing above
// this interface knows which driver is underneath, which is what lets the eh
// and cas layers be tested with no database at all.
type Engine interface {
	Querier
	// BeginTx starts a BEGIN IMMEDIATE transaction.
	BeginTx(ctx context.Context) (Tx, error)
}

// Apply bootstraps the schema in one BEGIN IMMEDIATE transaction: either the
// whole document lands or nothing does.
//
// The pragmas in block 1 run through the transaction's connection.
// journal_mode persists per database while foreign_keys is per connection, so
// the production adapter is also expected to set both on the pool (README.md)
// in order for later connections to inherit them.
func Apply(ctx context.Context, eng Engine, blocks []Block) error {
	stmts, err := flatten(blocks)
	if err != nil {
		return err
	}
	if len(stmts) == 0 {
		return nil
	}

	var pre, inTx []string
	for _, s := range stmts {
		if isStandalonePragma(s) {
			pre = append(pre, s)
		} else {
			inTx = append(inTx, s)
		}
	}
	for i, s := range pre {
		if _, err := eng.Exec(ctx, s); err != nil {
			return fmt.Errorf("%w: pragma %d: %w", ErrApplyFailed, i+1, err)
		}
	}
	if len(inTx) == 0 {
		return nil
	}

	tx, err := eng.BeginTx(ctx)
	if err != nil {
		return fmt.Errorf("%w: begin: %w", ErrApplyFailed, err)
	}
	for i, s := range inTx {
		if _, err := tx.Exec(ctx, s); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("%w: statement %d: %w", ErrApplyFailed, len(pre)+i+1, err)
		}
	}
	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("%w: commit: %w", ErrApplyFailed, err)
	}
	return nil
}

// flatten splits every block and concatenates the statements in document
// order.
func flatten(blocks []Block) ([]string, error) {
	var stmts []string
	for _, b := range blocks {
		s, err := SplitStatements(b.SQL)
		if err != nil {
			return nil, fmt.Errorf("store: block %d: %w", b.Index, err)
		}
		stmts = append(stmts, s...)
	}
	return stmts, nil
}

// VerifySchema asserts that the live database carries exactly the objects the
// schema document declares.
//
// The gateway calls this once at boot and refuses to serve on drift: a missing
// append-only trigger is a security regression, not a cosmetic one
// (backend.md §2.8).
func VerifySchema(ctx context.Context, eng Engine, blocks []Block) error {
	want, err := ParseCatalog(blocks)
	if err != nil {
		return err
	}
	rows, err := eng.Query(ctx, QueryCatalogSQL())
	if err != nil {
		return fmt.Errorf("store: catalog query: %w", err)
	}
	defer rows.Close()

	var live []MasterRow
	for rows.Next() {
		var r MasterRow
		if err := rows.Scan(&r.Type, &r.Name); err != nil {
			return fmt.Errorf("store: catalog scan: %w", err)
		}
		live = append(live, r)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("store: catalog iterate: %w", err)
	}
	return DiffCatalog(CatalogFromMasterRows(live), want)
}

// IsCatalogMismatch reports whether err means the live schema drifted. The
// gateway uses it to choose a "rebuild or refuse" response instead of a plain
// internal error.
func IsCatalogMismatch(err error) bool { return errors.Is(err, ErrCatalogMismatch) }

// isStandalonePragma reports whether stmt must run outside BEGIN IMMEDIATE.
// SQLite rejects journal_mode / synchronous changes inside a transaction.
func isStandalonePragma(stmt string) bool {
	s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(stmt), ";"))
	return strings.HasPrefix(strings.ToUpper(s), "PRAGMA")
}
