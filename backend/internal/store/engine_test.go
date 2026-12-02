package store

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
)

// fakeEngine is a recording Engine. It never executes SQL; it captures the
// exact call sequence so tests can assert on transaction discipline (one
// BEGIN IMMEDIATE, every statement inside it, commit exactly once).
type fakeEngine struct {
	mu sync.Mutex

	execCalls  []string
	beginCalls int
	commits    int
	rollbacks  int

	inTx bool

	// failAt makes the Nth (1-based) Exec inside the transaction fail.
	failAt int
	// beginErr, when set, fails BeginTx.
	beginErr error
	// masterRows is what Query returns (catalog introspection).
	masterRows []MasterRow
}

func (f *fakeEngine) Exec(_ context.Context, q string, _ ...any) (Result, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.execCalls = append(f.execCalls, q)
	if f.failAt > 0 && len(f.execCalls) == f.failAt {
		return nil, errors.New("injected exec failure")
	}
	return fakeResult{}, nil
}

func (f *fakeEngine) Query(_ context.Context, q string, _ ...any) (Rows, error) {
	if !strings.Contains(strings.ToLower(q), "sqlite_master") {
		return nil, errors.New("fakeEngine: unexpected query " + q)
	}
	return &fakeRows{rows: f.masterRows}, nil
}

func (f *fakeEngine) QueryRow(ctx context.Context, q string, args ...any) Row {
	rows, err := f.Query(ctx, q, args...)
	if err != nil {
		return fakeRow{err: err}
	}
	r := rows.(*fakeRows)
	if !r.Next() {
		return fakeRow{err: r.Err()}
	}
	return fakeRow{rows: r}
}

func (f *fakeEngine) BeginTx(_ context.Context) (Tx, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.beginErr != nil {
		return nil, f.beginErr
	}
	f.beginCalls++
	f.inTx = true
	return &fakeTx{eng: f}, nil
}

type fakeTx struct{ eng *fakeEngine }

func (t *fakeTx) Exec(ctx context.Context, q string, args ...any) (Result, error) {
	if !t.eng.inTx {
		return nil, errors.New("Exec outside transaction")
	}
	return t.eng.Exec(ctx, q, args...)
}
func (t *fakeTx) Query(ctx context.Context, q string, args ...any) (Rows, error) {
	return t.eng.Query(ctx, q, args...)
}
func (t *fakeTx) QueryRow(ctx context.Context, q string, args ...any) Row {
	return t.eng.QueryRow(ctx, q, args...)
}
func (t *fakeTx) Commit() error {
	t.eng.mu.Lock()
	defer t.eng.mu.Unlock()
	if !t.eng.inTx {
		return errors.New("Commit outside transaction")
	}
	t.eng.inTx = false
	t.eng.commits++
	return nil
}
func (t *fakeTx) Rollback() error {
	t.eng.mu.Lock()
	defer t.eng.mu.Unlock()
	if !t.eng.inTx {
		return nil
	}
	t.eng.inTx = false
	t.eng.rollbacks++
	return nil
}

type fakeResult struct{}

func (fakeResult) RowsAffected() (int64, error) { return 0, nil }
func (fakeResult) LastInsertId() (int64, error) { return 0, nil }

type fakeRows struct {
	rows []MasterRow
	i    int
	cur  MasterRow
	err  error
}

func (r *fakeRows) Next() bool {
	if r.i >= len(r.rows) {
		return false
	}
	r.cur = r.rows[r.i]
	r.i++
	return true
}
func (r *fakeRows) Scan(dest ...any) error {
	if len(dest) != 2 {
		return errors.New("fakeRows: want 2 scan targets")
	}
	typ, ok := dest[0].(*string)
	if !ok {
		return errors.New("fakeRows: target 0 must be *string")
	}
	name, ok := dest[1].(*string)
	if !ok {
		return errors.New("fakeRows: target 1 must be *string")
	}
	*typ, *name = r.cur.Type, r.cur.Name
	return nil
}
func (r *fakeRows) Err() error   { return r.err }
func (r *fakeRows) Close() error { return nil }
func (r *fakeRows) Columns() ([]string, error) {
	return []string{"type", "name"}, nil
}

type fakeRow struct {
	rows *fakeRows
	err  error
}

func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	return r.rows.Scan(dest...)
}

func TestApplyIssuesOneImmediateTransaction(t *testing.T) {
	blocks, err := Script(schemaDocPath)
	if err != nil {
		t.Fatalf("Script: %v", err)
	}
	eng := &fakeEngine{}
	if err := Apply(context.Background(), eng, blocks); err != nil {
		t.Fatalf("Apply: %v", err)
	}

	if eng.beginCalls != 1 {
		t.Errorf("BeginTx calls = %d, want 1", eng.beginCalls)
	}
	if eng.commits != 1 {
		t.Errorf("commits = %d, want 1", eng.commits)
	}
	if eng.rollbacks != 0 {
		t.Errorf("rollbacks = %d, want 0", eng.rollbacks)
	}
	if eng.inTx {
		t.Error("transaction still open after Apply")
	}
	if got, want := len(eng.execCalls), 59; got != want {
		t.Fatalf("exec calls = %d, want %d", got, want)
	}
	// The first statements are pragmas, in document order. Statement
	// terminators are stripped by the splitter, so compare without them.
	for i, want := range []string{
		"PRAGMA foreign_keys = ON",
		"PRAGMA journal_mode = WAL",
		"PRAGMA synchronous = NORMAL",
		"PRAGMA busy_timeout = 5000",
	} {
		if got := strings.TrimSuffix(strings.TrimSpace(eng.execCalls[i]), ";"); !strings.EqualFold(got, want) {
			t.Errorf("exec[%d] = %q, want %q", i, eng.execCalls[i], want)
		}
	}
}

func TestApplyRollsBackOnFailure(t *testing.T) {
	blocks, err := Script(schemaDocPath)
	if err != nil {
		t.Fatalf("Script: %v", err)
	}
	eng := &fakeEngine{failAt: 20}
	err = Apply(context.Background(), eng, blocks)
	if err == nil {
		t.Fatal("Apply should fail when a statement fails")
	}
	if !errors.Is(err, ErrApplyFailed) {
		t.Errorf("err = %v, want ErrApplyFailed", err)
	}
	if eng.commits != 0 {
		t.Errorf("commits = %d, want 0", eng.commits)
	}
	if eng.rollbacks != 1 {
		t.Errorf("rollbacks = %d, want 1", eng.rollbacks)
	}
	if !strings.Contains(err.Error(), "injected exec failure") {
		t.Errorf("error should wrap the driver error, got %v", err)
	}
}

func TestApplyBeginFailureIsWrapped(t *testing.T) {
	blocks, err := Script(schemaDocPath)
	if err != nil {
		t.Fatalf("Script: %v", err)
	}
	sentinel := errors.New("db is locked")
	eng := &fakeEngine{beginErr: sentinel}
	err = Apply(context.Background(), eng, blocks)
	if !errors.Is(err, sentinel) {
		t.Fatalf("err = %v, want wrapped sentinel", err)
	}
}

func TestApplyEmptyManifestIsNoop(t *testing.T) {
	eng := &fakeEngine{}
	if err := Apply(context.Background(), eng, nil); err != nil {
		t.Fatalf("Apply(nil): %v", err)
	}
	if eng.beginCalls != 0 {
		t.Errorf("BeginTx calls = %d, want 0 for empty manifest", eng.beginCalls)
	}
}

func TestVerifySchemaAgainstLiveCatalog(t *testing.T) {
	blocks, err := Script(schemaDocPath)
	if err != nil {
		t.Fatalf("Script: %v", err)
	}
	want, err := ParseCatalog(blocks)
	if err != nil {
		t.Fatalf("ParseCatalog: %v", err)
	}

	live := make([]MasterRow, 0, 64)
	for _, t := range want.Tables {
		live = append(live, MasterRow{Type: "table", Name: t})
	}
	for _, t := range want.Triggers {
		live = append(live, MasterRow{Type: "trigger", Name: t})
	}
	for _, t := range want.Indexes {
		live = append(live, MasterRow{Type: "index", Name: t})
	}
	// SQLite always adds these; they must not trip the verifier.
	live = append(live,
		MasterRow{Type: "table", Name: "sqlite_sequence"},
		MasterRow{Type: "index", Name: "sqlite_autoindex_meta_workspaces_1"},
	)

	eng := &fakeEngine{masterRows: live}
	if err := VerifySchema(context.Background(), eng, blocks); err != nil {
		t.Fatalf("VerifySchema on exact catalog: %v", err)
	}

	// Drop one trigger: the gateway must refuse to serve.
	eng.masterRows = live[:len(live)-3]
	err = VerifySchema(context.Background(), eng, blocks)
	if err == nil {
		t.Fatal("VerifySchema should fail when a trigger is missing")
	}
	if !errors.Is(err, ErrCatalogMismatch) {
		t.Fatalf("err = %v, want ErrCatalogMismatch", err)
	}
}
