package securepath

import (
	"strings"
	"unicode"
)

// Limits mirror the NTFS hard limits. MAX_PATH is 260 characters, of which 12
// are reserved for the classic "C:\<8.3 name>" form, so a component maxes out
// at 255 and a usable relative path is bounded by MaxPath. We are stricter than
// MAX_PATH for the whole path because the workspace view is later materialised
// into a real directory tree.
const (
	// MaxComponentLen is the longest permitted single path element, in bytes.
	MaxComponentLen = 255
	// MaxPathLen is the longest permitted whole relative path, in bytes.
	MaxPathLen = 260
)

// Character classes used by the rune policy. Named so no numeric literal
// appears in the validation logic.
const (
	// asciiMinPrintable is the first printable ASCII code point (space).
	asciiMinPrintable rune = 0x20
	// asciiDEL is the delete control character, unprintable but above 0x20.
	asciiDEL rune = 0x7F
)

// shortNameLimits are the NTFS 8.3 alias dimensions from
// docs/research/filesystem_tools.md item 16: at most 6 characters of stem and at
// most 3 characters of extension around the "~N" discriminator.
const (
	shortNameMaxStem        = 6
	shortNameMaxExt         = 3
	shortNameMinAliasNumber = '1'
)

// pathSeparators are the two characters that may never appear inside a single
// component. Both are separators on at least one supported host, so refusing
// them keeps the rule portable.
const pathSeparators = `/\`

// adsSeparator is the NTFS alternate-data-stream delimiter. It is also the
// Windows drive-letter delimiter, which is why a bare "C:" reports KindColon.
const adsSeparator = ':'

// trailingHazards are the characters NTFS silently strips or aliases when they
// end a component.
const trailingHazards = ". "

// normalizedSeparator is what backslashes become before splitting a relative
// path.
const normalizedSeparator = "/"

// reservedBaseNames are the Windows device names. Windows resolves these in any
// directory and with any extension, so checkReserved strips at the first '.' or
// ':' before comparing.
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

// reservedLookalikes are the non-ASCII spellings Windows also treats as device
// names. They are refused as whole base names because normalising them to ASCII
// would change the string we validate.
var reservedLookalikes = map[string]struct{}{
	"COM\u00B9": {}, "COM\u00B2": {}, "COM\u00B3": {},
	"LPT\u00B9": {}, "LPT\u00B2": {}, "LPT\u00B3": {},
}

// confusableSeparators are non-ASCII runes that render as '/' or ':' in most
// UIs. They are legal NTFS filename characters, but allowing them makes the
// workspace view ambiguous to the human reading it, so they are refused.
//
// This is the package's documented answer to non-ASCII input: no
// transliteration and no normalisation (either would make the validated string
// differ from the string handed to the OS), just a deny list of impersonators.
var confusableSeparators = map[rune]struct{}{
	'\uFF0F': {}, // FULLWIDTH SOLIDUS
	'\uFF3C': {}, // FULLWIDTH REVERSE SOLIDUS
	'\u2215': {}, // DIVISION SLASH
	'\u2044': {}, // FRACTION SLASH
	'\u2571': {}, // BOX DRAWINGS LIGHT DIAGONAL
	'\u29F8': {}, // BIG SOLIDUS
	'\uFF1A': {}, // FULLWIDTH COLON
	'\uFE13': {}, // PRESENTATION FORM FOR VERTICAL COLON
	'\uFE55': {}, // SMALL COLON
	'\uA789': {}, // MODIFIER LETTER COLON
	'\u2236': {}, // RATIO
}

// DefaultBlockedNames is the deny list from docs/workspace.md §1 "Canonical
// Path Guard": the VCS directory and the secrets files that a workspace view
// must never expose.
var DefaultBlockedNames = []string{".git", ".env", ".reassay"}

// Options configures validation. The zero Options is valid and means "apply the
// default guard exactly".
type Options struct {
	// BlockedNames replaces the default deny list when non-nil. Pass an empty
	// non-nil slice to disable deny-listing (useful for pure NTFS hazard
	// checks on a path that is not a workspace-relative path).
	BlockedNames []string
	// AllowReserved disables the reserved-device-name rule. Intended for tests
	// and for tooling that inspects hostile names rather than opening them.
	AllowReserved bool
	// AllowShortNames disables the 8.3 alias-shape rule.
	AllowShortNames bool
	// AllowNonASCII relaxes the rune policy to "printable only". Control,
	// space and format runes stay refused regardless.
	AllowNonASCII bool
	// MaxComponent and MaxPath override the length limits when non-zero.
	MaxComponent int
	MaxPath      int
}

// blocked folds the deny list to lower case, since a case-insensitive host would
// otherwise accept `.GIT`. A nil result means deny-listing is off.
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

// maxComponent returns the effective per-component byte limit.
func (o Options) maxComponent() int {
	if o.MaxComponent > 0 {
		return o.MaxComponent
	}
	return MaxComponentLen
}

// maxPath returns the effective whole-path byte limit.
func (o Options) maxPath() int {
	if o.MaxPath > 0 {
		return o.MaxPath
	}
	return MaxPathLen
}

// isASCIILetter reports whether b is an ASCII letter.
func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// isConfusableSeparator reports whether r impersonates a path separator or an
// ADS marker.
func isConfusableSeparator(r rune) bool {
	_, bad := confusableSeparators[r]
	return bad
}

// isASCIIControl reports whether r is an unprintable ASCII code point.
func isASCIIControl(r rune) bool {
	return r < asciiMinPrintable || r == asciiDEL
}

// isASCIIDigit reports whether b is an ASCII digit.
func isASCIIDigit(b byte) bool { return b >= '0' && b <= '9' }

// isPrintableRune reports whether r may appear in a name under both policies.
// A non-printable rune can never be a legitimate filename character, and U+FFFD
// would make an invalid UTF-8 sequence look like a valid name.
func isPrintableRune(r rune) bool {
	if unicode.IsControl(r) || unicode.IsSpace(r) || unicode.Is(unicode.Cs, r) {
		return false
	}
	return unicode.IsPrint(r)
}

// isInvisibleFormat reports whether r is a Unicode format character (ZWJ, RLO,
// BOM, ...). These are invisible and are a classic spoofing vector.
func isInvisibleFormat(r rune) bool { return unicode.Is(unicode.Cf, r) }

// isAllowedNonASCIIShape reports whether r is an acceptable non-ASCII character
// under the strict policy: a letter, digit, mark, or ordinary punctuation.
func isAllowedNonASCIIShape(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r) || unicode.IsPunct(r)
}

// allEqual reports whether every string in names is identical. An empty or
// single-element slice is trivially equal.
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
