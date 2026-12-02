package securepath

import (
	"fmt"
	"strings"
)

// ValidateComponent checks a single path element with the default guard.
func ValidateComponent(name string) error { return ValidateComponentOpts(name, Options{}) }

// ValidateComponentOpts checks a single path element.
//
// A component is a bare name: it must not contain '/' or '\\', must not be "."
// or "..", must not contain a colon anywhere, must not end in '.' or ' ', must
// not be a reserved device name (in any case, with or without an extension,
// including the non-ASCII lookalikes), must not look like an 8.3 alias, and
// must be a bounded run of printable characters.
//
// # Rule ordering is part of the contract
//
// Each hazard is reported by its most specific kind, and the order below is what
// makes "CON:stream" report KindReservedName rather than KindColon. Callers
// branch on the kind, so the order is not an implementation detail:
// TestValidateComponentHazardTable asserts the kind for every row.
func ValidateComponentOpts(name string, opts Options) error {
	// SAFETY: shape checks precede every table lookup, so no index below can
	// run on an empty string.
	if err := checkShape(name, opts); err != nil {
		return err
	}
	if err := checkDevice(name, opts); err != nil {
		return err
	}
	if err := checkRunes(name, opts); err != nil {
		return err
	}
	return checkBlocked(name, opts)
}

// checkShape rejects empty, over-long, dot, separator, trailing and colon forms.
func checkShape(name string, opts Options) error {
	if name == "" {
		return newError(KindEmpty, name, "component is empty")
	}
	if len(name) > opts.maxComponent() {
		return newError(KindTooLong, name,
			fmt.Sprintf("%d bytes exceeds the %d-byte component limit", len(name), opts.maxComponent()))
	}
	if name == "." || name == ".." {
		return newError(KindDot, name, "dot components are not permitted")
	}
	// Check separators before anything else so "a\\b" reports the separator
	// rather than whatever the last element happens to be.
	if strings.ContainsAny(name, pathSeparators) {
		return newError(KindSeparator, name, "path separator inside a single component")
	}
	// SAFETY: safe to index name[len-1] -- emptiness was rejected above.
	// Trailing dots and spaces are silently stripped or aliased by NTFS, so no
	// component may end in one. This single rule subsumes "..." and "foo. " and
	// is the hazard the OS will not report back to us.
	if last := name[len(name)-1]; strings.ContainsRune(trailingHazards, rune(last)) {
		return newError(KindTrailingDotSpace, name,
			fmt.Sprintf("trailing %q would be aliased away by the filesystem", last))
	}
	return nil
}

// checkDevice enforces the reserved-name rule and, after it, the ADS colon rule.
//
// Reserved names are checked first so that "CON:stream" is diagnosed as the
// device it is rather than as a generic stream.
func checkDevice(name string, opts Options) error {
	if !opts.AllowReserved {
		if err := checkReserved(name); err != nil {
			return err
		}
	}
	if i := strings.IndexByte(name, adsSeparator); i >= 0 {
		return newError(KindColon, name,
			fmt.Sprintf("':' at index %d would open an alternate data stream", i))
	}
	if !opts.AllowShortNames && IsShortName(name) {
		return newError(KindShortName, name, "matches the 8.3 short-name alias shape")
	}
	return nil
}

// checkBlocked applies the workspace deny list.
func checkBlocked(name string, opts Options) error {
	set := opts.blocked()
	if set == nil {
		return nil
	}
	if _, bad := set[strings.ToLower(name)]; bad {
		return newError(KindBlockedName, name, "deny-listed workspace element")
	}
	return nil
}

// checkReserved implements Windows' reserved-name semantics: strip everything
// from the first '.' and everything from the first ':', then compare upper-cased
// against the device table. That makes CON, con, Con.txt, CON.tar.gz and nul: all
// reserved, which is what NTFS actually does.
func checkReserved(name string) error {
	base := name
	if i := strings.IndexAny(base, ".:"); i >= 0 {
		base = base[:i]
	}
	// Trailing spaces are already refused by checkShape, but a name like "CON "
	// must still be caught if that rule is ever relaxed, so trim defensively.
	base = strings.TrimRight(base, " ")
	upper := strings.ToUpper(base)
	if _, bad := reservedBaseNames[upper]; bad {
		return newError(KindReservedName, name,
			fmt.Sprintf("%q is the reserved device name %s", base, upper))
	}
	if _, bad := reservedLookalikes[upper]; bad {
		return newError(KindReservedName, name,
			fmt.Sprintf("%q is a non-ASCII reserved device name", base))
	}
	return nil
}

// checkRunes enforces the character rule. ASCII printable characters are allowed;
// anything else must satisfy checkNonASCIIRune, unless the caller opted out.
func checkRunes(name string, opts Options) error {
	for _, r := range name {
		var err error
		if r <= asciiMaxASCII {
			err = checkASCIIRune(r, name)
		} else {
			err = checkNonASCIIRune(r, name, opts.AllowNonASCII)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// asciiMaxASCII is the last ASCII code point.
const asciiMaxASCII rune = 0x7F

// checkASCIIRune rejects the control range plus DEL. Separators and ':' are
// caught earlier, so nothing else in printable ASCII is hazardous.
func checkASCIIRune(r rune, name string) error {
	if isASCIIControl(r) {
		return newError(KindInvalidRune, name, fmt.Sprintf("control character U+%04X", r))
	}
	return nil
}

// checkNonASCIIRune applies the documented non-ASCII policy to one rune.
func checkNonASCIIRune(r rune, name string, allowAllPrintable bool) error {
	if !isPrintableRune(r) {
		return newError(KindInvalidRune, name, fmt.Sprintf("non-printable or space rune U+%04X", r))
	}
	if isInvisibleFormat(r) {
		return newError(KindInvalidRune, name, fmt.Sprintf("invisible format rune U+%04X", r))
	}
	if allowAllPrintable {
		return nil
	}
	if isConfusableSeparator(r) {
		return newError(KindInvalidRune, name,
			fmt.Sprintf("separator/colon lookalike U+%04X", r))
	}
	if !isAllowedNonASCIIShape(r) {
		return newError(KindInvalidRune, name, fmt.Sprintf("disallowed rune U+%04X", r))
	}
	return nil
}

// IsShortName reports whether name has the shape of an NTFS 8.3 alias:
// 1-6 characters that contain no dot, then '~', then a non-zero digit run,
// optionally followed by a '.' and up to three more characters.
//
// The research note gives `^[^.]{1,6}~[0-9]+(\.[^.]{0,3})?$`. The one refinement
// here is that the numeric tail must not start with '0': NTFS generates aliases
// numbered from 1, so `foo~0` is a real long name, not an alias. Rejecting it
// would be a false positive with no security benefit.
func IsShortName(name string) bool {
	_, tail, ok := splitAlias(name)
	if !ok {
		return false
	}
	digits, ok := aliasDigits(tail)
	if !ok || !allDigits(digits) {
		return false
	}
	return digits[0] != '0'
}

// splitAlias splits "stem~tail" and reports whether the stem can belong to an
// 8.3 alias: 1..shortNameMaxStem characters containing no dot.
func splitAlias(name string) (stem, tail string, ok bool) {
	tilde := strings.IndexByte(name, '~')
	if tilde < 0 {
		return "", "", false
	}
	stem, tail = name[:tilde], name[tilde+1:]
	if len(stem) < 1 || len(stem) > shortNameMaxStem || strings.ContainsRune(stem, '.') {
		return "", "", false
	}
	return stem, tail, true
}

// aliasDigits returns the digit run of an alias tail, validating the optional
// extension. It reports ok=false for an empty run or an extension longer than
// shortNameMaxExt (or one containing a further dot).
func aliasDigits(tail string) (digits string, ok bool) {
	dot := strings.IndexByte(tail, '.')
	if dot < 0 {
		return tail, tail != ""
	}
	digits, ext := tail[:dot], tail[dot+1:]
	if digits == "" || len(ext) > shortNameMaxExt || strings.ContainsRune(ext, '.') {
		return "", false
	}
	return digits, true
}

// allDigits reports whether b is a non-empty run of ASCII digits.
func allDigits(b string) bool {
	if b == "" {
		return false
	}
	for i := 0; i < len(b); i++ {
		if !isASCIIDigit(b[i]) {
			return false
		}
	}
	return true
}
