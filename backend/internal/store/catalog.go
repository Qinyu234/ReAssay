package store

import (
	"fmt"
	"sort"
	"strings"
)

const (
	kindTable   = "TABLE"
	kindTrigger = "TRIGGER"
	kindIndex   = "INDEX"
)

type Catalog struct {
	Tables   []string
	Triggers []string
	Indexes  []string
}

type MasterRow struct {
	Type string
	Name string
}

func QueryCatalogSQL() string {
	return `SELECT type, name FROM sqlite_master
WHERE type IN ('table','trigger','index')
ORDER BY type, name`
}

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

func hasIfNotExists(fields []string) bool {
	return len(fields) >= 3 &&
		strings.EqualFold(fields[0], wordIf) &&
		strings.EqualFold(fields[1], wordNot) &&
		strings.EqualFold(fields[2], wordExists)
}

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

func firstLine(s string) string {
	if nl := strings.IndexByte(s, '\n'); nl >= 0 {
		return strings.TrimSpace(s[:nl])
	}
	return strings.TrimSpace(s)
}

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

type CatalogDrift struct {
	MissingTables, ExtraTables     []string
	MissingTriggers, ExtraTriggers []string
	MissingIndexes, ExtraIndexes   []string
}

func (d *CatalogDrift) Empty() bool {
	return len(d.MissingTables) == 0 && len(d.ExtraTables) == 0 &&
		len(d.MissingTriggers) == 0 && len(d.ExtraTriggers) == 0 &&
		len(d.MissingIndexes) == 0 && len(d.ExtraIndexes) == 0
}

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

func (d *CatalogDrift) Unwrap() error { return ErrCatalogMismatch }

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
