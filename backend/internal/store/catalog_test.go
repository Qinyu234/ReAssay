package store

import (
	"errors"
	"strings"
	"testing"
)

func docCatalog(t *testing.T) Catalog {
	t.Helper()
	blocks, err := Script(schemaDocPath)
	if err != nil {
		t.Fatalf("Script: %v", err)
	}
	cat, err := ParseCatalog(blocks)
	if err != nil {
		t.Fatalf("ParseCatalog: %v", err)
	}
	return cat
}

func TestParseCatalogCountsMatchTheDocumentedPhysicalSchema(t *testing.T) {
	cat := docCatalog(t)

	if got, want := len(cat.Tables), 26; got != want {
		t.Errorf("tables = %d, want %d (%v)", got, want, cat.Tables)
	}
	if got, want := len(cat.Triggers), 19; got != want {
		t.Errorf("triggers = %d, want %d (%v)", got, want, cat.Triggers)
	}
	if got, want := len(cat.Indexes), 10; got != want {
		t.Errorf("indexes = %d, want %d (%v)", got, want, cat.Indexes)
	}
}

func TestParseCatalogExactNameSets(t *testing.T) {
	cat := docCatalog(t)

	wantTables := []string{
		"ast_programs", "branches", "context_events", "context_send_reservations",
		"context_streams", "derived_views", "domain_compensations", "exec_tickets",
		"file_blobs", "file_trees", "meta_app_connectors", "meta_endpoints",
		"meta_presets", "meta_workspace_roots", "meta_workspaces", "session_grants",
		"sessions", "snapshots", "source_invocations", "staged_reads",
		"trace_span_ends", "trace_span_events", "trace_span_starts", "turn_tokens",
		"tx_log", "workspace_copy_mounts",
	}
	if got := cat.Tables; !equalStrings(got, wantTables) {
		t.Fatalf("tables mismatch\n got: %v\nwant: %v", got, wantTables)
	}

	wantTriggers := []string{
		"trg_ctx_archived_no_event", "trg_ctx_archived_no_send",
		"trg_ctx_archived_no_upd", "trg_ctx_monotonic_taint",
		"trg_no_del_ctx_events", "trg_no_del_grants", "trg_no_del_presets",
		"trg_no_del_trace_ends", "trg_no_del_trace_events", "trg_no_del_trace_starts",
		"trg_no_del_tx_log", "trg_no_upd_ctx_events", "trg_no_upd_grants",
		"trg_no_upd_presets", "trg_no_upd_trace_ends", "trg_no_upd_trace_events",
		"trg_no_upd_trace_starts", "trg_no_upd_tx_log",
		"trg_session_monotonic_taint",
	}
	if got := cat.Triggers; !equalStrings(got, wantTriggers) {
		t.Fatalf("triggers mismatch\n got: %v\nwant: %v", got, wantTriggers)
	}

	wantIndexes := []string{
		"idx_exec_tickets_token", "idx_snapshots_wp_hlc", "idx_staged_reads_expiry",
		"idx_staged_reads_turn", "idx_trace_starts_branch", "idx_trace_starts_session",
		"idx_turn_tokens_sess_active", "idx_tx_log_branch_seq",
		"uq_ctx_send_active", "uq_tx_log_reversible_base",
	}
	if got := cat.Indexes; !equalStrings(got, wantIndexes) {
		t.Fatalf("indexes mismatch\n got: %v\nwant: %v", got, wantIndexes)
	}
}

func TestParseCatalogExcludesSQLiteAutoIndexesAndTableConstraints(t *testing.T) {
	cat := docCatalog(t)
	for _, name := range append(append([]string{}, cat.Indexes...), cat.Tables...) {
		if strings.HasPrefix(name, "sqlite_") {
			t.Fatalf("auto index %q leaked into catalog", name)
		}
	}
	// UNIQUE(...) inline constraints must not be reported as named indexes.
	for _, name := range cat.Indexes {
		if strings.Contains(name, "(") {
			t.Fatalf("inline constraint leaked as index name: %q", name)
		}
	}
}

func TestParseCatalogIsIdempotentAndSorted(t *testing.T) {
	first := docCatalog(t)
	second := docCatalog(t)
	if !equalStrings(first.Tables, second.Tables) ||
		!equalStrings(first.Triggers, second.Triggers) ||
		!equalStrings(first.Indexes, second.Indexes) {
		t.Fatal("ParseCatalog is not deterministic")
	}
	for _, group := range [][]string{first.Tables, first.Triggers, first.Indexes} {
		for i := 1; i < len(group); i++ {
			if group[i-1] >= group[i] {
				t.Fatalf("set is not sorted/unique at %d: %q >= %q", i, group[i-1], group[i])
			}
		}
	}
}

func TestParseCatalogRejectsMalformedCreate(t *testing.T) {
	_, err := ParseCatalog([]Block{{Index: 1, Lang: "sql", SQL: "CREATE TABLE ;"}})
	if !errors.Is(err, ErrMalformedDDL) {
		t.Fatalf("err = %v, want ErrMalformedDDL", err)
	}
}

func TestDiffCatalogReportsEveryDriftKind(t *testing.T) {
	want := Catalog{
		Tables:   []string{"a", "b"},
		Triggers: []string{"t1"},
		Indexes:  []string{"i1"},
	}
	got := Catalog{
		Tables:   []string{"a", "c"}, // b missing, c extra
		Triggers: []string{"t1"},
		Indexes:  []string{}, // i1 missing
	}
	err := DiffCatalog(got, want)
	if err == nil {
		t.Fatal("want drift error")
	}
	if !errors.Is(err, ErrCatalogMismatch) {
		t.Fatalf("err = %v, want ErrCatalogMismatch", err)
	}
	var drift *CatalogDrift
	if !errors.As(err, &drift) {
		t.Fatalf("err %v is not a *CatalogDrift", err)
	}
	if !equalStrings(drift.MissingTables, []string{"b"}) {
		t.Errorf("MissingTables = %v", drift.MissingTables)
	}
	if !equalStrings(drift.ExtraTables, []string{"c"}) {
		t.Errorf("ExtraTables = %v", drift.ExtraTables)
	}
	if !equalStrings(drift.MissingIndexes, []string{"i1"}) {
		t.Errorf("MissingIndexes = %v", drift.MissingIndexes)
	}
	if len(drift.MissingTriggers) != 0 || len(drift.ExtraTriggers) != 0 || len(drift.ExtraIndexes) != 0 {
		t.Errorf("unexpected drift: %+v", drift)
	}
}

func TestDiffCatalogCleanIsNil(t *testing.T) {
	cat := docCatalog(t)
	if err := DiffCatalog(cat, cat); err != nil {
		t.Fatalf("DiffCatalog(identical) = %v, want nil", err)
	}
}

func TestCatalogFromMasterRowsFiltersSQLiteInternals(t *testing.T) {
	rows := []MasterRow{
		{Type: "table", Name: "tx_log"},
		{Type: "table", Name: "sqlite_sequence"},
		{Type: "index", Name: "sqlite_autoindex_tx_log_1"},
		{Type: "index", Name: "idx_tx_log_branch_seq"},
		{Type: "trigger", Name: "trg_no_upd_tx_log"},
		{Type: "view", Name: "some_view"},
	}
	cat := CatalogFromMasterRows(rows)
	if !equalStrings(cat.Tables, []string{"tx_log"}) {
		t.Errorf("Tables = %v", cat.Tables)
	}
	if !equalStrings(cat.Indexes, []string{"idx_tx_log_branch_seq"}) {
		t.Errorf("Indexes = %v", cat.Indexes)
	}
	if !equalStrings(cat.Triggers, []string{"trg_no_upd_tx_log"}) {
		t.Errorf("Triggers = %v", cat.Triggers)
	}
}

func TestQueryCatalogSQLIsReadOnlyAndCoversAllThreeKinds(t *testing.T) {
	q := QueryCatalogSQL()
	up := strings.ToUpper(q)
	if !strings.HasPrefix(strings.TrimSpace(up), "SELECT") {
		t.Fatalf("catalog query must be read-only, got %q", q)
	}
	for _, kind := range []string{"'table'", "'trigger'", "'index'", "sqlite_master"} {
		if !strings.Contains(strings.ToLower(q), strings.ToLower(kind)) {
			t.Errorf("catalog query missing %s", kind)
		}
	}
	if strings.Contains(up, "INSERT") || strings.Contains(up, "UPDATE") || strings.Contains(up, "DELETE") {
		t.Error("catalog query must not mutate")
	}
}

func TestRequiredImmutabilityTriggerCoverage(t *testing.T) {
	cat := docCatalog(t)
	have := make(map[string]bool, len(cat.Triggers))
	for _, t := range cat.Triggers {
		have[t] = true
	}
	// backend.md §2.8: these tables reject UPDATE/DELETE at the DB layer.
	for _, table := range []string{
		"tx_log", "context_events", "session_grants", "meta_presets",
		"trace_span_starts", "trace_span_ends", "trace_span_events",
	} {
		for _, kind := range []string{"upd", "del"} {
			name := "trg_no_" + kind + "_" + shortName(table)
			if !have[name] {
				t.Errorf("missing immutability trigger %s for %s", name, table)
			}
		}
	}
}

// shortName maps a table name to the abbreviation the doc uses in trigger
// names (trg_no_upd_ctx_events, not trg_no_upd_context_events).
func shortName(table string) string {
	switch table {
	case "context_events":
		return "ctx_events"
	case "session_grants":
		return "grants"
	case "meta_presets":
		return "presets"
	case "trace_span_starts":
		return "trace_starts"
	case "trace_span_ends":
		return "trace_ends"
	case "trace_span_events":
		return "trace_events"
	}
	return table
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
