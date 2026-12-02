package store

import (
	"fmt"
	"strings"
)

// SQL lexing constants. They exist as names because the splitter's behaviour is
// a contract (it decides how many Exec calls bootstrap makes), and a bare
// literal in a state machine is unreadable.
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

// SplitStatements divides a SQL block into individually executable statements.
//
// It understands exactly the three lexical hazards present in the schema
// document and no more:
//
//   - line comments (-- ... EOL) and block comments (/* ... */),
//   - quoted text ('...', "...") where a semicolon is data,
//   - trigger bodies (BEGIN ... END) where semicolons are structural but the
//     statement must still reach the driver whole.
//
// It is not a SQL parser. Returning ErrUnbalancedSQL for a dangling BEGIN is
// the entire validation budget: the document is first-party and is asserted by
// tests.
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

// splitStep consumes one lexical unit at or after i, writing it to cur, and
// returns the index just past it plus whether that unit was a top-level
// terminator the caller must act on.
//
// The caller-acts-on-';' signalling exists because a semicolon inside a
// trigger body is structural (it must stay in the statement) while one outside
// it terminates the statement — and either way the cursor has to advance, so
// the decision cannot be left to the caller's inspection of src[i].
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

// skipLineComment consumes " -- ... \n" and writes a newline so tokens on
// either side cannot be glued together.
func skipLineComment(src string, i int, cur *strings.Builder) int {
	for i < len(src) && src[i] != '\n' {
		i++
	}
	cur.WriteByte('\n')
	return i
}

// skipBlockComment consumes "/* ... */" and writes a space for the same reason.
func skipBlockComment(src string, i int, cur *strings.Builder) int {
	i += len("/*")
	for i+1 < len(src) && !(src[i] == commentStar && src[i+1] == slashChar) {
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

// copyQuoted copies a quoted literal verbatim, handling the doubled-quote
// escape, and returns the index just past the closing quote.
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
		// A doubled quote is an escaped quote, not a terminator.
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

// copyWord copies an identifier or keyword, tracking trigger-body depth.
//
// BEGIN only opens a body when something precedes it (a trigger header) and
// never at statement start, where it would be a transaction control token the
// Engine owns. Matching is done on the upper-cased form: SQLite keywords are
// case-insensitive, but the document's spelling is preserved in the output.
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

// readWord returns the identifier at the head of s verbatim, upper-cased for
// keyword comparison, and its byte length.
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
