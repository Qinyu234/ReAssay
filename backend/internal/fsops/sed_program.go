package fsops

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

type SedProgram struct {
	HasRange bool

	StartLine int
	EndLine   int

	Find string

	Replace string

	Global bool
}

var sedEscapes = map[byte]byte{
	'\\': '\\',
	'/':  '/',
	'n':  '\n',
	't':  '\t',
	'r':  '\r',
}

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

func ParseSedProgram(src string) (SedProgram, error) {
	p, err := parseSedProgram(src)
	if err != nil {

		return SedProgram{}, err
	}
	return p, nil
}

func parseSedProgram(src string) (SedProgram, error) {
	var p SedProgram
	if src == "" {
		return p, newError(CodeInvalidProgram, "empty program")
	}
	if !utf8.ValidString(src) {
		return p, newError(CodeInvalidProgram, "program is not valid UTF-8")
	}
	i := 0

	if i < len(src) && isASCIIDigit(src[i]) {
		start, next, err := parseSedNumber(src, i, "start line")
		if err != nil {
			return p, err
		}
		i = next
		if i >= len(src) || src[i] != ',' {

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

		return p, newError(CodeInvalidProgram, "empty search text")
	}
	replace, next, err := readSedField(src, i)
	if err != nil {
		return p, err
	}
	i = next
	switch {
	case i == len(src):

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

		return 0, i, sedErr(start, what+" must be >= 1")
	}
	return n, i, nil
}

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

				return "", i, sedErr(i, "unknown escape")
			}
			b.WriteByte(e)
			i += 2
		case c < 0x20 || c == 0x7f:

			return "", i, sedErr(i, "raw control byte must be escaped")
		default:
			b.WriteByte(c)
			i++
		}
	}
	return "", i, sedErr(i, "unterminated program")
}

func sedErr(off int, msg string) *Error {
	return newErrorf(CodeInvalidProgram, "%s at offset %d", msg, off).
		withDetail("offset", off)
}

func isASCIIDigit(c byte) bool { return c >= '0' && c <= '9' }
