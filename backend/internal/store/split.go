package store

import (
	"fmt"
	"strings"
)

const (
	wordBegin  = "BEGIN"
	wordEnd    = "END"
	wordCreate = "CREATE"
	wordUnique = "UNIQUE"
	wordIf     = "IF"
	wordNot    = "NOT"
	wordExists = "EXISTS"

	quoteSingle = '\''
	quoteDouble = '"'
	quoteBack   = '`'
	commentDash = '-'
	commentStar = '*'
	slashChar   = '/'
)

func SplitStatements(block string) ([]string, error) {
	var (
		out     []string
		cur     strings.Builder
		depth   int
		pending bool
	)

	for i := 0; i < len(block); {
		next, terminated := splitStep(block, i, &cur, &depth, &pending)
		if terminated {
			if s := strings.TrimSpace(cur.String()); s != "" {
				out = append(out, s)
			}
			cur.Reset()
			pending = false
		}
		i = next
	}
	if depth != 0 {
		return nil, fmt.Errorf("%w: %d unclosed BEGIN", ErrUnbalancedSQL, depth)
	}
	if s := strings.TrimSpace(cur.String()); s != "" {
		out = append(out, s)
	}
	return out, nil
}

func splitStep(src string, i int, cur *strings.Builder, depth *int, pending *bool) (next int, terminated bool) {
	switch c := src[i]; {
	case c == commentDash && i+1 < len(src) && src[i+1] == commentDash:
		return skipLineComment(src, i, cur), false
	case c == slashChar && i+1 < len(src) && src[i+1] == commentStar:
		return skipBlockComment(src, i, cur), false
	case c == quoteSingle || c == quoteDouble || c == quoteBack:
		return copyQuoted(src, i, cur), false
	case c == ';':
		if *depth > 0 {
			cur.WriteByte(c)
			return i + 1, false
		}
		return i + 1, true
	case isWordStart(c):
		return copyWord(src, i, cur, depth, pending), false
	default:
		if !*pending && !isSpace(c) {
			*pending = true
		}
		cur.WriteByte(c)
		return i + 1, false
	}
}

func skipLineComment(src string, i int, cur *strings.Builder) int {
	for i < len(src) && src[i] != '\n' {
		i++
	}
	cur.WriteByte('\n')
	return i
}

func skipBlockComment(src string, i int, cur *strings.Builder) int {
	i += len("/*")
	for i+1 < len(src) && (src[i] != commentStar || src[i+1] != slashChar) {
		i++
	}
	if i+1 < len(src) {
		i += len("*/")
	} else {
		i = len(src)
	}
	cur.WriteByte(' ')
	return i
}

func copyQuoted(src string, i int, cur *strings.Builder) int {
	quote := src[i]
	cur.WriteByte(quote)
	i++
	for i < len(src) {
		if src[i] != quote {
			cur.WriteByte(src[i])
			i++
			continue
		}

		if i+1 < len(src) && src[i+1] == quote {
			cur.WriteString(src[i : i+2])
			i += 2
			continue
		}
		cur.WriteByte(src[i])
		return i + 1
	}
	return i
}

func copyWord(src string, i int, cur *strings.Builder, depth *int, pending *bool) int {
	raw, upper, n := readWord(src[i:])
	switch upper {
	case wordBegin:
		if *pending {
			*depth++
		}
	case wordEnd:
		if *pending && *depth > 0 {
			*depth--
		}
	}
	if !*pending && raw != "" {
		*pending = true
	}
	cur.WriteString(raw)
	return i + n
}

func readWord(s string) (raw, upper string, n int) {
	for n < len(s) && isWordChar(s[n]) {
		n++
	}
	raw = s[:n]
	return raw, strings.ToUpper(raw), n
}

func isWordStart(c byte) bool {
	return c == '_' || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
}

func isWordChar(c byte) bool {
	return isWordStart(c) || (c >= '0' && c <= '9')
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}
