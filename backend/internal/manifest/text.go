package manifest

import (
	"regexp"
	"strings"
)

// This file holds the lexical helpers the contract scanner and the schema
// builder share. Nothing here knows about methods or JSON Schema; it only knows
// how to walk TypeScript-shaped text without being fooled by strings, comments
// or bracket nesting.
//
// invariant: every splitter is depth-aware and string-aware. A naive
// strings.Split here would cut `{ kind: "path"|"snapshot" }` at the wrong `|`
// and silently produce a wrong schema — the failure mode the golden test exists
// to catch.

var identRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// balanced reports whether every bracket opened in s is closed by end of input.
func balanced(s string) bool {
	depth := 0
	inStr := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inStr != 0:
			if c == '\\' {
				i++
			} else if c == inStr {
				inStr = 0
			}
		case c == '"' || c == '\'':
			inStr = c
		case c == '{' || c == '(' || c == '[':
			depth++
		case c == '}' || c == ')' || c == ']':
			depth--
		}
	}
	return depth == 0
}

// splitTopLevel splits on sep wherever bracket depth is zero and we are not in a
// string literal.
func splitTopLevel(s string, sep byte) []string {
	return splitTopLevelAny(s, string(sep))
}

// splitTopLevelAny splits on any byte in seps at zero bracket depth.
func splitTopLevelAny(s string, seps string) []string {
	var (
		out   []string
		start int
		depth int
		inStr byte
	)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inStr != 0:
			if c == '\\' {
				i++
			} else if c == inStr {
				inStr = 0
			}
		case c == '"' || c == '\'':
			inStr = c
		case c == '{' || c == '(' || c == '[' || c == '<':
			depth++
		case c == '}' || c == ')' || c == ']' || c == '>':
			if depth > 0 {
				depth--
			}
		case depth == 0 && strings.IndexByte(seps, c) >= 0:
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

// splitFields cuts an object literal body into field declarations. Both `;` and
// `,` separate fields: the contract's comment-defined types use commas while its
// signatures use semicolons.
func splitFields(body string) []string {
	var out []string
	for _, part := range splitTopLevelAny(body, ";,") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// splitField reads `name?: type`, or the bare `name` shorthand. A bare shorthand
// returns an empty type, which params() rejects and object() records as a DDL
// column reference (we do not invent types the contract never states).
func splitField(f string) (name string, optional bool, typ string, err error) {
	f = strings.TrimSpace(f)
	if m := fieldRe.FindStringSubmatch(f); m != nil {
		return m[1], m[2] == "?", strings.TrimSpace(m[3]), nil
	}
	if m := bareFieldRe.FindStringSubmatch(f); m != nil {
		return m[1], m[2] == "?", "", nil
	}
	return "", false, "", errUnparsableField{f: f}
}

// errUnparsableField names the offending text; generation failures are build
// defects and must point at the exact contract fragment.
type errUnparsableField struct{ f string }

func (e errUnparsableField) Error() string {
	return "unparsable field declaration " + quote(e.f)
}

// genericArg matches `Name<inner>` and returns inner.
func genericArg(expr, name string) (string, bool) {
	prefix := name + "<"
	if !strings.HasPrefix(expr, prefix) || !strings.HasSuffix(expr, ">") {
		return "", false
	}
	inner := expr[len(prefix) : len(expr)-1]
	if !balanced(inner) {
		return "", false
	}
	return inner, true
}

// arraySuffix matches `Inner[]`.
func arraySuffix(expr string) (string, bool) {
	if !strings.HasSuffix(expr, "[]") {
		return "", false
	}
	inner := strings.TrimSpace(expr[:len(expr)-2])
	if inner == "" {
		return "", false
	}
	return inner, true
}

// unwrapBraces strips one balanced layer of `{ ... }`.
func unwrapBraces(s string) (string, bool) {
	if len(s) < 2 || s[0] != '{' || s[len(s)-1] != '}' {
		return "", false
	}
	inner := s[1 : len(s)-1]
	if !balanced(inner) {
		return "", false
	}
	return inner, true
}

// unquote returns the contents of a single-quoted or double-quoted literal.
func unquote(s string) (string, bool) {
	if len(s) < 2 {
		return "", false
	}
	q := s[0]
	if (q != '"' && q != '\'') || s[len(s)-1] != q {
		return "", false
	}
	inner := s[1 : len(s)-1]
	if strings.IndexByte(inner, q) >= 0 {
		return "", false
	}
	return inner, true
}

// quote renders s for an error message without importing fmt at call sites.
func quote(s string) string { return "\"" + s + "\"" }

// stripComments removes `//` line comments without touching string literals.
func stripComments(s string) string {
	var b strings.Builder
	inStr := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inStr != 0:
			b.WriteByte(c)
			if c == '\\' && i+1 < len(s) {
				b.WriteByte(s[i+1])
				i++
			} else if c == inStr {
				inStr = 0
			}
		case c == '"' || c == '\'' || c == '`':
			inStr = c
			b.WriteByte(c)
		case c == '/' && i+1 < len(s) && s[i+1] == '/':
			for i < len(s) && s[i] != '\n' {
				i++
			}
			if i < len(s) {
				b.WriteByte('\n')
			}
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// matchingParen returns the index of the `)` that closes the depth-0 group in s,
// where s starts immediately after the opening paren.
func matchingParen(s string) int {
	depth := 0
	inStr := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inStr != 0:
			if c == '\\' {
				i++
			} else if c == inStr {
				inStr = 0
			}
		case c == '"' || c == '\'' || c == '`':
			inStr = c
		case c == '(':
			depth++
		case c == ')':
			if depth == 0 {
				return i
			}
			depth--
		}
	}
	return -1
}

// indexTopArrow returns the index of the depth-0 `->` in s.
func indexTopArrow(s string) int {
	depth := 0
	inStr := byte(0)
	for i := 0; i < len(s)-1; i++ {
		c := s[i]
		switch {
		case inStr != 0:
			if c == '\\' {
				i++
			} else if c == inStr {
				inStr = 0
			}
		case c == '"' || c == '\'' || c == '`':
			inStr = c
		case c == '(' || c == '{' || c == '[':
			depth++
		case c == ')' || c == '}' || c == ']':
			if depth > 0 {
				depth--
			}
		case depth == 0 && c == '-' && s[i+1] == '>':
			return i
		}
	}
	return -1
}

// backtickSpans returns the contents of every `...` span in s.
func backtickSpans(s string) []string {
	var out []string
	for {
		i := strings.Index(s, "`")
		if i < 0 {
			return out
		}
		rest := s[i+1:]
		j := strings.Index(rest, "`")
		if j < 0 {
			return out
		}
		out = append(out, rest[:j])
		s = rest[j+1:]
	}
}
