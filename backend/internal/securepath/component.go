package securepath

import (
	"fmt"
	"strings"
)

func ValidateComponent(name string) error { return ValidateComponentOpts(name, Options{}) }

func ValidateComponentOpts(name string, opts Options) error {
	// SAFETY: shape checks precede table lookups; no unchecked index below.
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

	if strings.ContainsAny(name, pathSeparators) {
		return newError(KindSeparator, name, "path separator inside a single component")
	}
	// SAFETY: name non-empty (emptiness rejected above); index len-1 is safe.
	if last := name[len(name)-1]; strings.ContainsRune(trailingHazards, rune(last)) {
		return newError(KindTrailingDotSpace, name,
			fmt.Sprintf("trailing %q would be aliased away by the filesystem", last))
	}
	return nil
}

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

func checkReserved(name string) error {
	base := name
	if i := strings.IndexAny(base, ".:"); i >= 0 {
		base = base[:i]
	}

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

const asciiMaxASCII rune = 0x7F

func checkASCIIRune(r rune, name string) error {
	if isASCIIControl(r) {
		return newError(KindInvalidRune, name, fmt.Sprintf("control character U+%04X", r))
	}
	return nil
}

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
