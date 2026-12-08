package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

type Result interface {
	RowsAffected() (int64, error)
	LastInsertId() (int64, error)
}

type Rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close() error
	Columns() ([]string, error)
}

type Row interface {
	Scan(dest ...any) error
}

type Tx interface {
	Exec(ctx context.Context, query string, args ...any) (Result, error)
	Query(ctx context.Context, query string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) Row
	Commit() error
	Rollback() error
}

type Querier interface {
	Exec(ctx context.Context, query string, args ...any) (Result, error)
	Query(ctx context.Context, query string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) Row
}

type Engine interface {
	Querier

	BeginTx(ctx context.Context) (Tx, error)
}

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

func IsCatalogMismatch(err error) bool { return errors.Is(err, ErrCatalogMismatch) }

func isStandalonePragma(stmt string) bool {
	s := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(stmt), ";"))
	return strings.HasPrefix(strings.ToUpper(s), "PRAGMA")
}
