package manifest

import (
	"regexp"
	"strings"
)

var identRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func balanced(s string) bool {
	depth := 0
	inStr := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inStr != 0:
			switch c {
			case '\\':
				i++
			case inStr:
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

func splitTopLevel(s string, sep byte) []string {
	return splitTopLevelAny(s, string(sep))
}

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
			switch c {
			case '\\':
				i++
			case inStr:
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

func splitFields(body string) []string {
	var out []string
	for _, part := range splitTopLevelAny(body, ";,") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, p)
		}
	}
	return out
}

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

type errUnparsableField struct{ f string }

func (e errUnparsableField) Error() string {
	return "unparsable field declaration " + quote(e.f)
}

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

func quote(s string) string { return "\"" + s + "\"" }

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

func matchingParen(s string) int {
	depth := 0
	inStr := byte(0)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case inStr != 0:
			switch c {
			case '\\':
				i++
			case inStr:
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

func indexTopArrow(s string) int {
	depth := 0
	inStr := byte(0)
	for i := 0; i < len(s)-1; i++ {
		c := s[i]
		switch {
		case inStr != 0:
			switch c {
			case '\\':
				i++
			case inStr:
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
