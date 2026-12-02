package securepath

import (
	"strings"
	"unicode"
)

const (
	MaxComponentLen = 255

	MaxPathLen = 260
)

const (
	asciiMinPrintable rune = 0x20

	asciiDEL rune = 0x7F
)

const (
	shortNameMaxStem        = 6
	shortNameMaxExt         = 3
	shortNameMinAliasNumber = '1'
)

const pathSeparators = `/\`

const adsSeparator = ':'

const trailingHazards = ". "

const normalizedSeparator = "/"

var reservedBaseNames = map[string]struct{}{
	"CON":  {},
	"PRN":  {},
	"AUX":  {},
	"NUL":  {},
	"COM1": {}, "COM2": {}, "COM3": {}, "COM4": {}, "COM5": {},
	"COM6": {}, "COM7": {}, "COM8": {}, "COM9": {},
	"LPT1": {}, "LPT2": {}, "LPT3": {}, "LPT4": {}, "LPT5": {},
	"LPT6": {}, "LPT7": {}, "LPT8": {}, "LPT9": {},
}

var reservedLookalikes = map[string]struct{}{
	"COM\u00B9": {}, "COM\u00B2": {}, "COM\u00B3": {},
	"LPT\u00B9": {}, "LPT\u00B2": {}, "LPT\u00B3": {},
}

var confusableSeparators = map[rune]struct{}{
	'\uFF0F': {},
	'\uFF3C': {},
	'\u2215': {},
	'\u2044': {},
	'\u2571': {},
	'\u29F8': {},
	'\uFF1A': {},
	'\uFE13': {},
	'\uFE55': {},
	'\uA789': {},
	'\u2236': {},
}

var DefaultBlockedNames = []string{".git", ".env", ".reassay"}

type Options struct {
	BlockedNames []string

	AllowReserved bool

	AllowShortNames bool

	AllowNonASCII bool

	MaxComponent int
	MaxPath      int
}

func (o Options) blocked() map[string]struct{} {
	names := o.BlockedNames
	if names == nil {
		names = DefaultBlockedNames
	}
	if len(names) == 0 {
		return nil
	}
	set := make(map[string]struct{}, len(names))
	for _, n := range names {
		set[strings.ToLower(n)] = struct{}{}
	}
	return set
}

func (o Options) maxComponent() int {
	if o.MaxComponent > 0 {
		return o.MaxComponent
	}
	return MaxComponentLen
}

func (o Options) maxPath() int {
	if o.MaxPath > 0 {
		return o.MaxPath
	}
	return MaxPathLen
}

func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func isConfusableSeparator(r rune) bool {
	_, bad := confusableSeparators[r]
	return bad
}

func isASCIIControl(r rune) bool {
	return r < asciiMinPrintable || r == asciiDEL
}

func isASCIIDigit(b byte) bool { return b >= '0' && b <= '9' }

func isPrintableRune(r rune) bool {
	if unicode.IsControl(r) || unicode.IsSpace(r) || unicode.Is(unicode.Cs, r) {
		return false
	}
	return unicode.IsPrint(r)
}

func isInvisibleFormat(r rune) bool { return unicode.Is(unicode.Cf, r) }

func isAllowedNonASCIIShape(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || unicode.IsPunct(r)
}

func allEqual(names []string) bool {
	if len(names) < 2 {
		return true
	}
	for _, n := range names[1:] {
		if n != names[0] {
			return false
		}
	}
	return true
}
