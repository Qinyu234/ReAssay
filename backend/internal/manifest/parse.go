package manifest

import (
	"regexp"
	"strings"
)

// This file is the contract scanner: markdown in, method statements out. It only
// recognises the shapes api_contract.md actually uses (fenced `ts` blocks with
// `method(params) -> returns`, `Errors:` lines, `// Type = ...` definitions, and
// the prose method groups of §1.6); anything else is ignored rather than guessed.
//
// invariant: a method statement is emitted only when it has a name, a balanced
// parameter list and a non-empty return type. A half-parsed signature is a
// contract defect and fails generation loudly instead of producing a partial
// tool — a silently dropped method is a privilege-boundary bug, because the
// gateway routes by this table.

var (
	headingRe    = regexp.MustCompile(`^###\s+(\d+\.\d+)\s+(.+)$`)
	methodHeadRe = regexp.MustCompile(`^\s*([a-z_][a-z0-9_]*(?:\.[a-z_][a-z0-9_]*)*)\s*\(`)
	errorRe      = regexp.MustCompile("`(Err[A-Za-z0-9_]+)`")
	typeDefRe    = regexp.MustCompile(`//\s*([A-Z][A-Za-z0-9]*)\s*=\s*(.*)$`)
	fieldRe      = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*(\?)?\s*:\s*(.+)$`)
	bareFieldRe  = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*(\?)?$`)
	proseGroupRe = regexp.MustCompile(`^([a-z_][a-z0-9_]*(?:\.[a-z_][a-z0-9_]*)*)\.([a-z_][a-z0-9_]*(?:/[a-z_][a-z0-9_]*)+)$`)
)

const (
	fenceTSOpen  = "```ts"
	fenceClose   = "```"
	errorsPrefix = "Errors:"
)

// builtinDefs are the contract's ambient types. The port names Hlc without ever
// giving it a shape; this definition is pinned from the DDL column pair it maps
// onto (schema_and_contracts.md §1.2: every stamped row carries `hlc_wall_ms` +
// `hlc_counter`) and is listed as a spec ambiguity in the package README so the
// pin stays visible rather than buried in the scanner.
var builtinDefs = map[string]string{
	"Hlc": "{ wall_ms: number; counter: number }",
}

// section is one `### 1.x` grouping of the contract: the methods it declares and
// the error set that applies to them.
type section struct {
	num        string
	title      string
	errors     []string
	statements []statement
}

// statement is one method signature: the wire name, the raw parameter-object
// text, and the raw return-type text.
type statement struct {
	method  string
	params  string
	returns string
}

// parseSections splits the contract into sections and collects each section's
// method statements, in declaration order.
func parseSections(doc string) ([]section, error) {
	var (
		out     []section
		current *section
		inFence bool
		fence   []string
		body    strings.Builder
	)
	for _, ln := range strings.Split(doc, "\n") {
		line := strings.TrimRight(ln, "\r")
		if m := headingRe.FindStringSubmatch(line); m != nil && !inFence {
			if current != nil {
				current.statements = append(current.statements, proseStatements(body.String())...)
				out = append(out, *current)
			}
			body.Reset()
			current = &section{num: m[1], title: cleanTitle(m[2])}
			continue
		}
		if current == nil {
			continue
		}
		body.WriteString(line)
		body.WriteString("\n")
		trimmed := strings.TrimSpace(line)
		switch {
		case trimmed == fenceTSOpen:
			inFence, fence = true, nil
		case trimmed == fenceClose && inFence:
			inFence = false
			current.statements = append(current.statements, splitStatements(strings.Join(fence, "\n"))...)
		case inFence:
			fence = append(fence, line)
		case strings.HasPrefix(trimmed, errorsPrefix):
			for _, m := range errorRe.FindAllStringSubmatch(trimmed, -1) {
				current.errors = append(current.errors, m[1])
			}
		}
	}
	if current != nil {
		current.statements = append(current.statements, proseStatements(body.String())...)
		out = append(out, *current)
	}
	return out, nil
}

// proseStatements extracts method groups the contract declares in prose rather
// than in a ts block (§1.6 spells out meta.* as `meta.x.list/create`).
func proseStatements(body string) []statement {
	var out []statement
	for _, span := range backtickSpans(body) {
		m := proseGroupRe.FindStringSubmatch(span)
		if m == nil {
			continue
		}
		for _, op := range strings.Split(m[2], "/") {
			out = append(out, statement{method: m[1] + "." + op})
		}
	}
	return out
}

// cleanTitle trims a heading to its short section label.
func cleanTitle(raw string) string {
	t := strings.ReplaceAll(strings.TrimSpace(raw), "`", "")
	if i := strings.Index(t, " ("); i > 0 {
		t = t[:i]
	}
	return strings.TrimSpace(t)
}

// splitStatements cuts a ts block into `method(params) -> returns` statements.
//
// A statement ends at a newline outside strings, comments and bracket nesting,
// and only once the return type is present: the contract puts the return type on
// the lines after the arrow, so an empty tail must not end the statement.
func splitStatements(code string) []statement {
	var (
		out   []statement
		start int
		depth int
	)
	inStr, inCmt := byte(0), false
	for i := 0; i < len(code); i++ {
		c := code[i]
		switch {
		case inCmt:
			if c == '\n' {
				inCmt = false
				if depth == 0 && appendStatement(&out, code[start:i]) {
					start = i + 1
				}
			}
		case inStr != 0:
			if c == '\\' && inStr != '`' {
				i++
			} else if c == inStr {
				inStr = 0
			}
		case c == '/' && i+1 < len(code) && code[i+1] == '/':
			inCmt = true
			i++
		case c == '"' || c == '\'' || c == '`':
			inStr = c
		case c == '(' || c == '{' || c == '[':
			depth++
		case c == ')' || c == '}' || c == ']':
			if depth > 0 {
				depth--
			}
		case c == '\n' && depth == 0:
			if appendStatement(&out, code[start:i]) {
				start = i + 1
			}
		}
	}
	appendStatement(&out, code[start:])
	return out
}

// appendStatement parses one candidate statement and appends it when complete.
// It reports whether the candidate was consumed, which advances the scanner.
func appendStatement(out *[]statement, raw string) bool {
	text := stripComments(raw)
	m := methodHeadRe.FindStringSubmatchIndex(text)
	if m == nil || strings.TrimSpace(text[:m[0]]) != "" {
		return false
	}
	arrow := indexTopArrow(text)
	if arrow < 0 {
		return false
	}
	open := strings.Index(text[m[0]:m[1]], "(")
	if open < 0 {
		return false
	}
	open += m[0]
	closeAt := matchingParen(text[open+1:])
	if closeAt < 0 {
		return false
	}
	ret := strings.TrimSpace(text[arrow+2:])
	if ret == "" {
		return false
	}
	*out = append(*out, statement{
		method:  text[m[2]:m[3]],
		params:  strings.TrimSpace(text[open+1 : open+1+closeAt]),
		returns: ret,
	})
	return true
}

// extractTypeDefs collects `// Name = <type>` declarations, joining continuation
// lines whose braces are still open (the contract wraps TxLogRow and
// ContextEvent that way) and allowing a definition to start mid-line, as
// `... b: SnapRef }) -> // SnapRef = { snap_id } | { hlc: Hlc }` does.
func extractTypeDefs(doc string) map[string]string {
	out := map[string]string{}
	lines := strings.Split(doc, "\n")
	for i := 0; i < len(lines); i++ {
		m := typeDefRe.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		name, expr := m[1], strings.TrimSpace(strings.TrimPrefix(m[2], "//"))
		for !balanced(expr) && i+1 < len(lines) {
			next := strings.TrimSpace(lines[i+1])
			if typeDefRe.MatchString(next) {
				break
			}
			i++
			expr += " " + strings.TrimSpace(strings.TrimPrefix(next, "//"))
		}
		out[name] = strings.TrimSpace(expr)
	}
	return out
}
