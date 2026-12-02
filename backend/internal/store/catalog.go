package store

import (
	"fmt"
	"sort"
	"strings"
)

// SQL object kinds reported by CREATE parsing and by sqlite_master.
const (
	kindTable   = "TABLE"
	kindTrigger = "TRIGGER"
	kindIndex   = "INDEX"
)

// Catalog is the named schema objects the gateway asserts on before it accepts
// traffic. Every slice is sorted and de-duplicated.
type Catalog struct {
	Tables   []string
	Triggers []string
	Indexes  []string
}

// MasterRow is one (type, name) row from the catalog introspection query.
type MasterRow struct {
	Type string
	Name string
}

// QueryCatalogSQL is the read-only introspection query.
//
// Only (type, name) is selected: live DDL text is never compared to the
// document's text, because a formatting difference in a database is not drift
// while a missing object is.
func QueryCatalogSQL() string {
	return `SELECT type, name FROM sqlite_master
WHERE type IN ('table','trigger','index')
ORDER BY type, name`
}

// CatalogFromMasterRows builds a Catalog from sqlite_master rows, dropping the
// bookkeeping objects SQLite creates on its own (sqlite_sequence,
// sqlite_autoindex_*, ...) that no schema document declares.
func CatalogFromMasterRows(rows []MasterRow) Catalog {
	var tables, triggers, indexes []string
	for _, r := range rows {
		if strings.HasPrefix(r.Name, "sqlite_") {
			continue
		}
		switch r.Type {
		case "table":
			tables = append(tables, r.Name)
		case "trigger":
			triggers = append(triggers, r.Name)
		case "index":
			indexes = append(indexes, r.Name)
		}
	}
	return Catalog{
		Tables:   sortedUnique(tables),
		Triggers: sortedUnique(triggers),
		Indexes:  sortedUnique(indexes),
	}
}

// ParseCatalog derives the expected object set from the schema document.
//
// It sees only what the document declares and touches no database, which is
// what makes it usable as the oracle in DiffCatalog.
func ParseCatalog(blocks []Block) (Catalog, error) {
	var tables, triggers, indexes []string
	for _, b := range blocks {
		stmts, err := SplitStatements(b.SQL)
		if err != nil {
			return Catalog{}, fmt.Errorf("store: block %d: %w", b.Index, err)
		}
		for _, stmt := range stmts {
			kind, name, err := parseCreate(stmt)
			if err != nil {
				return Catalog{}, err
			}
			switch kind {
			case kindTable:
				tables = append(tables, name)
			case kindTrigger:
				triggers = append(triggers, name)
			case kindIndex:
				indexes = append(indexes, name)
			}
		}
	}
	return Catalog{
		Tables:   sortedUnique(tables),
		Triggers: sortedUnique(triggers),
		Indexes:  sortedUnique(indexes),
	}, nil
}

// parseCreate extracts (KIND, name) from "CREATE [UNIQUE] TABLE|TRIGGER|INDEX
// [IF NOT EXISTS] name".
//
// It returns kind "" for statements it does not claim (PRAGMA, CREATE VIEW),
// and ErrMalformedDDL when a claimed statement carries no usable name.
func parseCreate(stmt string) (kind, name string, err error) {
	fields := strings.Fields(stripLeadingComments(stmt))
	if len(fields) == 0 || !strings.EqualFold(fields[0], wordCreate) {
		return "", "", nil
	}

	i := 1
	if i < len(fields) && strings.EqualFold(fields[i], wordUnique) {
		i++
	}
	if i >= len(fields) {
		return "", "", fmt.Errorf("%w: %q", ErrMalformedDDL, firstLine(stmt))
	}
	objKind := strings.ToUpper(fields[i])
	if objKind != kindTable && objKind != kindTrigger && objKind != kindIndex {
		return "", "", nil
	}
	i++
	if hasIfNotExists(fields[i:]) {
		i += 3
	}
	if i >= len(fields) {
		return "", "", fmt.Errorf("%w: %q", ErrMalformedDDL, firstLine(stmt))
	}

	ident := strings.Trim(strings.TrimSpace(fields[i]), "`\"[]")
	if ident == "" || strings.ContainsAny(ident, "(;,=") {
		return "", "", fmt.Errorf("%w: %q", ErrMalformedDDL, firstLine(stmt))
	}
	return objKind, ident, nil
}

// hasIfNotExists reports whether fields starts with IF NOT EXISTS.
func hasIfNotExists(fields []string) bool {
	return len(fields) >= 3 &&
		strings.EqualFold(fields[0], wordIf) &&
		strings.EqualFold(fields[1], wordNot) &&
		strings.EqualFold(fields[2], wordExists)
}

// stripLeadingComments removes leading line and block comments so the first
// field is the statement keyword.
func stripLeadingComments(s string) string {
	for {
		s = strings.TrimSpace(s)
		switch {
		case strings.HasPrefix(s, "--"):
			nl := strings.IndexByte(s, '\n')
			if nl < 0 {
				return ""
			}
			s = s[nl+1:]
		case strings.HasPrefix(s, "/*"):
			end := strings.Index(s, "*/")
			if end < 0 {
				return ""
			}
			s = s[end+len("*/"):]
		default:
			return s
		}
	}
}

// firstLine returns the statement's first line, for error messages.
func firstLine(s string) string {
	if nl := strings.IndexByte(s, '\n'); nl >= 0 {
		return strings.TrimSpace(s[:nl])
	}
	return strings.TrimSpace(s)
}

// sortedUnique returns a sorted, de-duplicated copy of in.
func sortedUnique(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	sort.Strings(in)
	out := in[:1]
	for _, s := range in[1:] {
		if s != out[len(out)-1] {
			out = append(out, s)
		}
	}
	return out
}

// CatalogDrift enumerates the differences between a live database and the
// schema document. An empty slice means "no drift in this category".
type CatalogDrift struct {
	MissingTables, ExtraTables     []string
	MissingTriggers, ExtraTriggers []string
	MissingIndexes, ExtraIndexes   []string
}

// Empty reports whether the catalogs agree.
func (d *CatalogDrift) Empty() bool {
	return len(d.MissingTables) == 0 && len(d.ExtraTables) == 0 &&
		len(d.MissingTriggers) == 0 && len(d.ExtraTriggers) == 0 &&
		len(d.MissingIndexes) == 0 && len(d.ExtraIndexes) == 0
}

// Error renders the drift in a form that names every offending object.
func (d *CatalogDrift) Error() string {
	var parts []string
	add := func(label string, names []string) {
		if len(names) > 0 {
			parts = append(parts, label+": "+strings.Join(names, ","))
		}
	}
	add("missing tables", d.MissingTables)
	add("extra tables", d.ExtraTables)
	add("missing triggers", d.MissingTriggers)
	add("extra triggers", d.ExtraTriggers)
	add("missing indexes", d.MissingIndexes)
	add("extra indexes", d.ExtraIndexes)
	return fmt.Sprintf("%v: %s", ErrCatalogMismatch, strings.Join(parts, "; "))
}

// Unwrap lets errors.Is(err, ErrCatalogMismatch) succeed.
func (d *CatalogDrift) Unwrap() error { return ErrCatalogMismatch }

// DiffCatalog compares a live catalog against the document-derived
// expectation.
//
// Extra objects are reported as well as missing ones: an unexpected trigger is
// exactly as dangerous as an absent one, since either changes what the database
// will let a writer do.
func DiffCatalog(live, want Catalog) error {
	d := &CatalogDrift{
		MissingTables:   missing(want.Tables, live.Tables),
		ExtraTables:     missing(live.Tables, want.Tables),
		MissingTriggers: missing(want.Triggers, live.Triggers),
		ExtraTriggers:   missing(live.Triggers, want.Triggers),
		MissingIndexes:  missing(want.Indexes, live.Indexes),
		ExtraIndexes:    missing(live.Indexes, want.Indexes),
	}
	if d.Empty() {
		return nil
	}
	return d
}

// missing returns the elements of want absent from have. Both inputs are
// sorted, so the result is sorted.
func missing(want, have []string) []string {
	if len(want) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(have))
	for _, h := range have {
		set[h] = struct{}{}
	}
	var out []string
	for _, w := range want {
		if _, ok := set[w]; !ok {
			out = append(out, w)
		}
	}
	return out
}
