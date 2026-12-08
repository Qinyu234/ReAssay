package manifest

import (
	"regexp"
	"strings"
)

var (
	headingRe     = regexp.MustCompile(`^(?:##|###)\s+(\d+(?:\.\d+)?)\s+(.+)$`)
	methodHeadRe  = regexp.MustCompile(`^\s*([a-z_][a-z0-9_]*(?:\.[a-z_][a-z0-9_]*)*)\s*\(`)
	errorRe       = regexp.MustCompile("`(Err[A-Za-z0-9_]+)`")
	typeDefRe     = regexp.MustCompile(`(?:type\s+|//\s*)([A-Z][A-Za-z0-9]*)\s*=\s*(.*)$`)
	fieldRe       = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*(\?)?\s*:\s*(.+)$`)
	bareFieldRe   = regexp.MustCompile(`^([A-Za-z_][A-Za-z0-9_]*)\s*(\?)?$`)
	proseGroupRe  = regexp.MustCompile(`^([a-z_][a-z0-9_]*(?:\.[a-z_][a-z0-9_]*)*)\.([a-z_][a-z0-9_]*(?:/[a-z_][a-z0-9_]*)+)$`)
	proseMethodRe = regexp.MustCompile(`[a-z_][a-z0-9_]*(?:\.[a-z_][a-z0-9_]*)+`)
)

const (
	fenceTSOpen  = "```ts"
	fenceClose   = "```"
	errorsPrefix = "Errors:"
)

var builtinDefs = map[string]string{
	"Hlc": "{ wall_ms: number; counter: number }",
}

type section struct {
	num        string
	title      string
	errors     []string
	statements []statement
}

type statement struct {
	method  string
	params  string
	returns string
}

func parseSections(doc string) []section {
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
	return out
}

func proseStatements(body string) []statement {
	var out []statement
	for _, span := range backtickSpans(body) {
		for _, part := range strings.Split(span, " / ") {
			if m := proseGroupRe.FindStringSubmatch(part); m != nil {
				for _, op := range strings.Split(m[2], "/") {
					appendProseMethod(&out, m[1]+"."+op)
				}
				continue
			}
			for _, method := range proseMethodRe.FindAllString(part, -1) {
				appendProseMethod(&out, method)
			}
		}
	}
	return out
}

func appendProseMethod(out *[]statement, method string) {
	if !strings.HasPrefix(method, "meta.") {
		return
	}
	*out = append(*out, statement{method: method})
}

func cleanTitle(raw string) string {
	t := strings.ReplaceAll(strings.TrimSpace(raw), "`", "")
	if i := strings.Index(t, " ("); i > 0 {
		t = t[:i]
	}
	return strings.TrimSpace(t)
}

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
				if depth == 0 && !strings.HasSuffix(strings.TrimSpace(stripComments(code[start:i])), "->") {
					appendStatement(&out, code[start:i])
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
			if !strings.HasSuffix(strings.TrimSpace(stripComments(code[start:i])), "->") {
				appendStatement(&out, code[start:i])
				start = i + 1
			}
		}
	}
	appendStatement(&out, code[start:])
	return out
}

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
		out[name] = strings.TrimSpace(strings.TrimSuffix(expr, ";"))
	}
	return out
}
