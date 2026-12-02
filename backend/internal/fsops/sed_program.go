package fsops

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// SedProgram is the parsed form of fs_sed's substitution subset.
//
// # Why this is not sed
//
// docs/filesystem.md §3 rejects arbitrary sed scripts at parse time, and §2
// scopes fs_sed to a "bounded line edit" that subsumes char edits at whole-line
// granularity. So fs_sed does not accept sed syntax; it accepts exactly one
// production, with the following deliberate differences from real sed:
//
//   - the find side is a LITERAL, never a BRE/ERE. There is no metacharacter
//     handling, so `.` is a period and `*` is an asterisk. That removes the
//     catastrophic-backtracking surface and the "which regex dialect" question.
//   - the replace side is a LITERAL with no backreferences (`&`, `\1` are just
//     characters). A backreference is the only way a sed script can emit text it
//     did not contain, which would make the AST printer non-idempotent.
//   - a range is mandatory-or-absent, never open-ended (`1,$`, `/re/,/re/`).
//     "$" as an address would make the program depend on file length at parse
//     time, and regex addresses reintroduce regex parsing.
//   - only 'g' is accepted as a flag. `p`, `i`, `w file` and `e` are the
//     scripting surface §3 rejects; `w`/`e` are also file/exec effects.
//
// # Canonical form (JCS-compatible)
//
// A program is stored in ast_programs, so it must have exactly one textual
// spelling. parseSedProgram ACCEPTS ONLY canonical spellings and rejects
// non-canonical ones, which makes the round-trip property structural rather than
// lucky:
//
//	parse(s) == (ast, nil)  =>  sedProgramString(ast) == s
//
// Escapes in find/replace are closed: '\\', '\/', '\n', '\t', '\r'. Any other
// backslash sequence is rejected, so `\d` cannot mean "literal d" in one build
// and "digit class" in another. Bytes outside printable ASCII must be valid
// UTF-8 and may appear raw (JSON strings carry them fine); control bytes must be
// escaped, so a raw tab is rejected. Numbers are plain decimal without a leading
// zero or '+', so there is one spelling of every address.
//
// # Fuzz contract (see sed_fuzz_test.go)
//
//   - accepted programs round-trip byte-identically through the printer;
//   - rejected programs produce no AST and therefore cannot have applied
//     anything: ApplySed is only reachable with a parsed program;
//   - parsing is total: no panic for any input.

// SedProgram is one anchored literal substitution.
type SedProgram struct {
	// HasRange is false when the program applies to the whole file.
	HasRange bool
	// StartLine and EndLine are 1-based inclusive, meaningful only when
	// HasRange.
	StartLine int
	EndLine   int
	// Find is the literal to search for; never empty.
	Find string
	// Replace is the literal substituted in.
	Replace string
	// Global replaces every occurrence on a line rather than the first.
	Global bool
}

// sedEscapes is the closed escape table. Order matters for the printer's
// determinism only through the lookup, not through iteration.
var sedEscapes = map[byte]byte{
	'\\': '\\',
	'/':  '/',
	'n':  '\n',
	't':  '\t',
	'r':  '\r',
}

// sedUnescape maps a byte to its canonical escape letter, or 0 when the byte
// needs no escaping.
func sedEscapeLetter(c byte) byte {
	switch c {
	case '\\':
		return '\\'
	case '/':
		return '/'
	case '\n':
		return 'n'
	case '\t':
		return 't'
	case '\r':
		return 'r'
	default:
		return 0
	}
}

// sedProgramString renders the canonical spelling of p.
func sedProgramString(p SedProgram) string {
	var b strings.Builder
	if p.HasRange {
		b.WriteString(strconv.Itoa(p.StartLine))
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(p.EndLine))
	}
	b.WriteByte('s')
	b.WriteByte('/')
	writeSedEscaped(&b, p.Find)
	b.WriteByte('/')
	writeSedEscaped(&b, p.Replace)
	b.WriteByte('/')
	if p.Global {
		b.WriteByte('g')
	}
	return b.String()
}

func writeSedEscaped(b *strings.Builder, s string) {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if e := sedEscapeLetter(c); e != 0 {
			b.WriteByte('\\')
			b.WriteByte(e)
			continue
		}
		b.WriteByte(c)
	}
}

// ParseSedProgram parses a canonical program. It returns ErrInvalidProgram with
// the offending byte offset for every refusal, so the UI can point at the typo.
func ParseSedProgram(src string) (SedProgram, error) {
	p, err := parseSedProgram(src)
	if err != nil {
		// invariant: no partially parsed program escapes. This is where "rejected programs
		// never execute partial effects" is enforced.
		return SedProgram{}, err
	}
	return p, nil
}

// parseSedProgram builds the AST, returning the zero value on every error path via
// ParseSedProgram's wrapper.
func parseSedProgram(src string) (SedProgram, error) {
	var p SedProgram
	if src == "" {
		return p, newError(CodeInvalidProgram, "empty program")
	}
	if !utf8.ValidString(src) {
		return p, newError(CodeInvalidProgram, "program is not valid UTF-8")
	}
	i := 0
	// Optional range: digits [ ',' digits ].
	if i < len(src) && isASCIIDigit(src[i]) {
		start, next, err := parseSedNumber(src, i, "start line")
		if err != nil {
			return p, err
		}
		i = next
		if i >= len(src) || src[i] != ',' {
			// A bare number followed by anything other than ',' is not a
			// production: sed's `3d`/`3p` are commands we do not have.
			return p, sedErr(i, "expected ',' after a line address")
		}
		i++
		end, next, err := parseSedNumber(src, i, "end line")
		if err != nil {
			return p, err
		}
		i = next
		if end < start {
			return p, newErrorf(CodeInvalidProgram, "end line %d precedes start line %d", end, start)
		}
		p.HasRange, p.StartLine, p.EndLine = true, start, end
	}
	if i >= len(src) || src[i] != 's' {
		return p, sedErr(i, "expected 's'")
	}
	i++
	if i >= len(src) || src[i] != '/' {
		return p, sedErr(i, "expected '/' delimiter")
	}
	i++
	find, next, err := readSedField(src, i)
	if err != nil {
		return p, err
	}
	i = next
	if find == "" {
		// An empty find is either a no-op or an insertion at every position
		// depending on the dialect; refusing keeps the operator single-valued.
		return p, newError(CodeInvalidProgram, "empty search text")
	}
	replace, next, err := readSedField(src, i)
	if err != nil {
		return p, err
	}
	i = next
	switch {
	case i == len(src):
		// no flags
	case src[i] == 'g':
		p.Global = true
		i++
		if i != len(src) {
			return p, sedErr(i, "trailing bytes after 'g'")
		}
	default:
		return p, sedErr(i, "unknown flag")
	}
	p.Find, p.Replace = find, replace
	return p, nil
}

// parseSedNumber reads a canonical decimal at src[i:], returning its value and the
// index just past it. Leading zeros, a bare '+', a zero value and overflow are
// all refused: each would give a second spelling of an existing address.
func parseSedNumber(src string, i int, what string) (int, int, error) {
	start := i
	for i < len(src) && isASCIIDigit(src[i]) {
		i++
	}
	digits := src[start:i]
	if len(digits) == 0 {
		return 0, i, sedErr(start, "expected "+what)
	}
	if len(digits) > 1 && digits[0] == '0' {
		return 0, i, sedErr(start, what+" has a leading zero")
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0, i, sedErr(start, what+" out of range")
	}
	if n < 1 {
		// sed addresses are 1-based; 0 is a 0,addr form we do not have.
		return 0, i, sedErr(start, what+" must be >= 1")
	}
	return n, i, nil
}

// readSedField reads an escaped field up to the next unescaped '/'. The
// canonical-spelling rule is enforced here: an escape must be one of the closed
// set, and a control byte must arrive escaped.
func readSedField(src string, i int) (string, int, error) {
	var b strings.Builder
	for i < len(src) {
		c := src[i]
		switch {
		case c == '/':
			return b.String(), i + 1, nil
		case c == '\\':
			if i+1 >= len(src) {
				return "", i, sedErr(i, "trailing backslash")
			}
			e, ok := sedEscapes[src[i+1]]
			if !ok {
				// Reject the whole escape rather than guessing. A lenient
				// reading would make the printer emit a different spelling than
				// the caller wrote, breaking round-trip.
				return "", i, sedErr(i, "unknown escape")
			}
			b.WriteByte(e)
			i += 2
		case c < 0x20 || c == 0x7f:
			// Raw control bytes have a canonical escaped spelling, so accepting
			// them raw would give two spellings.
			return "", i, sedErr(i, "raw control byte must be escaped")
		default:
			b.WriteByte(c)
			i++
		}
	}
	return "", i, sedErr(i, "unterminated program")
}

// sedErr builds an ErrInvalidProgram carrying the byte offset.
func sedErr(off int, msg string) *Error {
	return newErrorf(CodeInvalidProgram, "%s at offset %d", msg, off).
		withDetail("offset", off)
}

func isASCIIDigit(c byte) bool { return c >= '0' && c <= '9' }
