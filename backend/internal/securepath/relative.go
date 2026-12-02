package securepath

import (
	"fmt"
	"strings"
)

// ValidateRelative checks a forward-slash separated, workspace-relative path
// with the default guard.
func ValidateRelative(rel string) error { return ValidateRelativeOpts(rel, Options{}) }

// ValidateRelativeOpts checks a forward-slash separated, workspace-relative
// path. Every element is run through ValidateComponentOpts, and the empty element
// produced by a repeated or trailing separator is refused rather than skipped.
//
// # Containment invariant
//
// This is the function path traversal is stopped at. If it returns nil then the
// input contains no '..' element, no absolute prefix, and no component that the
// host filesystem could resolve outside the directory it was joined to:
//
//   - every element is a validated bare component (see ValidateComponentOpts),
//     so no element can be "..", contain a separator, or smuggle an ADS;
//   - no element is empty, so "a//b" and "a/b/" are refused instead of being
//     silently reinterpreted into a different path than the caller wrote;
//   - the whole path is not absolute, has no drive letter, and is not UNC.
//
// FuzzContainment asserts the resulting property directly: for every accepted
// input, cleaning and joining with a root stays inside that root.
//
// Backslashes are converted to slashes before splitting because a Windows caller
// can produce them and treating `..\\x` as one innocuous component would be a
// trivial escape.
func ValidateRelativeOpts(rel string, opts Options) error {
	if err := checkRelShape(rel, opts); err != nil {
		return err
	}
	// SAFETY: checkRelShape has rejected every absolute form, so the split below
	// cannot produce a leading empty element that means "root".
	normalised := strings.ReplaceAll(rel, `\`, normalizedSeparator)
	for _, part := range strings.Split(normalised, normalizedSeparator) {
		// Refuse empty elements rather than skipping them: "a//b" and
		// "a//../../x" must not be silently reinterpreted.
		if part == "" {
			return newError(KindEmpty, rel, "empty path element from a repeated or trailing separator")
		}
		if err := ValidateComponentOpts(part, opts); err != nil {
			return err
		}
	}
	return nil
}

// checkRelShape rejects the whole-path hazards before any splitting happens.
func checkRelShape(rel string, opts Options) error {
	if rel == "" {
		return newError(KindEmpty, rel, "relative path is empty")
	}
	if len(rel) > opts.maxPath() {
		return newError(KindTooLong, rel,
			fmt.Sprintf("%d bytes exceeds the %d-byte path limit", len(rel), opts.maxPath()))
	}
	if err := checkAbsolute(rel); err != nil {
		return err
	}
	return nil
}

// checkAbsolute rejects a leading separator and a drive-letter prefix.
//
// UNC and device paths need no separate rule: `\\server\share`,
// `\\?\C:\x` and `\\.\X` all begin with a separator, and `//server/share` with a
// forward slash, so the leading-separator branch already refuses every one of
// them. A dedicated UNC test here would be unreachable code -- the CRAP report
// caught exactly that, and the branch was deleted rather than left as a
// never-taken guard. TestAttackCorpus still pins all five UNC spellings.
func checkAbsolute(rel string) error {
	if strings.HasPrefix(rel, "/") || strings.HasPrefix(rel, `\`) {
		return newError(KindAbsolute, rel, "leading separator")
	}
	if len(rel) >= 2 && rel[1] == adsSeparator && isASCIILetter(rel[0]) {
		return newError(KindAbsolute, rel, "drive-letter prefix")
	}
	return nil
}
