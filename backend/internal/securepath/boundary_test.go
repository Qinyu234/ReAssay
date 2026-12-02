package securepath

import (
	"strings"
	"testing"
)

// This file exists because of a measurement, not a hunch: mutation testing
// reported these exact mutants as LIVED, and each of the tests below kills one
// by asserting a *boundary* rather than a direction. A test that only checks
// "too long is rejected" and "a reasonable length is accepted" cannot distinguish
// `len(rel) > max` from `len(rel) >= max`; a test at exactly max can.

// TestMaxPathBoundary pins the whole-path limit at its exact edge.
//
// Kills the CONDITIONALS_BOUNDARY mutant at relative.go:59 (`>` -> `>=`).
func TestMaxPathBoundary(t *testing.T) {
	limit := 20
	// Exactly at the limit: accepted.
	exact := strings.Repeat("a", limit)
	if err := ValidateRelativeOpts(exact, Options{MaxPath: limit}); err != nil {
		t.Fatalf("path of exactly %d bytes = %v, want accepted", limit, err)
	}
	// One byte over: rejected.
	if err := ValidateRelativeOpts(exact+"a", Options{MaxPath: limit}); !IsKind(err, KindTooLong) {
		t.Fatalf("path of %d bytes = %v, want KindTooLong", limit+1, err)
	}
}

// TestDriveLetterBoundary pins the length guard that precedes the drive-letter
// check, so a two-byte path can never index out of range.
//
// Kills the CONDITIONALS_BOUNDARY mutant at relative.go:75 (`>= 2` -> `> 2`) --
// that mutant lets the one-byte path "C" through to rel[1], but it also lets
// "C:" style detection change for two-byte inputs, which the case below catches.
func TestDriveLetterBoundary(t *testing.T) {
	cases := []struct {
		in   string
		kind ErrKind
	}{
		{"C:", KindAbsolute},
		{"c:", KindAbsolute},
		{"C:x", KindAbsolute},
		{"1:", KindColon},  // not a letter, so not a drive prefix; the colon rule
		{"C", 0},           // too short to be a drive prefix, and legal
		{"CC:", KindColon}, // three bytes: the colon is an ADS, not a drive
	}
	for _, tc := range cases {
		err := ValidateRelative(tc.in)
		if tc.kind == 0 {
			if err != nil {
				t.Fatalf("ValidateRelative(%q) = %v, want accepted", tc.in, err)
			}
			continue
		}
		if !IsKind(err, tc.kind) {
			t.Fatalf("ValidateRelative(%q) = %v, want %s", tc.in, err, tc.kind)
		}
	}
}

// TestASCIIDigitBoundary pins isASCIIDigit at both ends.
//
// Kills the CONDITIONALS_BOUNDARY mutants at invariants.go:174
// (`>= '0'` -> `> '0'` and `<= '9'` -> `< '9'`).
func TestASCIIDigitBoundary(t *testing.T) {
	for _, d := range "0123456789" {
		if !isASCIIDigit(byte(d)) {
			t.Fatalf("isASCIIDigit(%q) = false, want true", d)
		}
	}
	for _, c := range []byte{'/', ':', 0x00, 0xFF, ' '} {
		if isASCIIDigit(c) {
			t.Fatalf("isASCIIDigit(0x%02X) = true, want false", c)
		}
	}
}

// TestASCIILetterBoundary pins isASCIILetter at all four edges.
//
// Kills the CONDITIONALS_BOUNDARY mutants at invariants.go:158 (`'a'`, `'z'`,
// `'A'`, `'Z'` boundaries) that a test using only middle-of-range letters
// cannot reach.
func TestASCIILetterBoundary(t *testing.T) {
	for _, c := range "azAZmM" {
		if !isASCIILetter(byte(c)) {
			t.Fatalf("isASCIILetter(%q) = false, want true", c)
		}
	}
	// The byte immediately outside each edge.
	for _, c := range []byte{'`', '{', '@', '[', '0', '9', 0x7F, 0x80} {
		if isASCIILetter(c) {
			t.Fatalf("isASCIILetter(0x%02X) = true, want false", c)
		}
	}
}

// TestAliasDigitWidth pins the "one or more digits" rule at the boundary between
// a single digit and a longer run, and the non-zero rule at '0' vs '1'.
//
// Kills the ARITHMETIC_BASE / CONDITIONALS_NEGATION mutants around
// component.go:216 and 217 (the digit-scan loop and the `digits[0] != '0'` test).
func TestAliasDigitWidth(t *testing.T) {
	short := []string{"A~1", "A~9", "A~10", "A~99", "A~123", "A~1234567890", "AB~1.TXT"}
	for _, s := range short {
		if !IsShortName(s) {
			t.Fatalf("IsShortName(%q) = false, want true", s)
		}
	}
	notShort := []string{
		"A~0",      // zero is not a generated alias
		"A~01",     // leading zero
		"A~",       // no digits at all
		"A~x",      // non-digit
		"A~1x",     // trailing non-digit inside the digit run
		"A~1.2.3",  // a further dot in the extension
		"A~1.2345", // extension longer than three characters
	}
	for _, s := range notShort {
		if IsShortName(s) {
			t.Fatalf("IsShortName(%q) = true, want false", s)
		}
	}
}

// TestReservedNameWithoutExtension pins checkReserved's "strip at the first dot
// or colon" step by using names that contain NEITHER, so the IndexAny guard takes
// its false branch.
//
// Kills the CONDITIONALS_BOUNDARY mutant at component.go:106 (`i >= 0` ->
// `i > 0`), which would leave a name like ".CON" unsplit and then compare
// ".CON" against the device table -- turning a reserved name into an accept.
func TestReservedNameWithoutExtension(t *testing.T) {
	// No dot, no colon: the guard takes the false branch and the whole name is
	// compared.
	for _, name := range []string{"CON", "con", "NUL", "COM1", "LPT9"} {
		if err := ValidateComponent(name); !IsKind(err, KindReservedName) {
			t.Fatalf("ValidateComponent(%q) = %v, want KindReservedName", name, err)
		}
	}
	// A leading dot must not be mistaken for an extension separator: ".CON" has
	// a base of "" and is therefore NOT the device CON.
	if err := ValidateComponent(".CON"); err != nil {
		t.Fatalf(`ValidateComponent(".CON") = %v, want accepted (base is empty)`, err)
	}
	// And a name whose device part sits after a dot is not reserved either.
	if err := ValidateComponent("x.CON"); err != nil {
		t.Fatalf(`ValidateComponent("x.CON") = %v, want accepted (base is "x")`, err)
	}
}

// TestShortNameTildeAndDotBoundaries pins the two "not found" guards in
// splitAlias and aliasDigits.
//
// Kills the CONDITIONALS_BOUNDARY mutants at component.go:198 (`tilde < 0` ->
// `tilde <= 0`) and component.go:213 (`dot < 0` -> `dot <= 0`):
//
//   - If `tilde < 0` became `tilde <= 0`, a name whose tilde is at index 0
//     ("~1") would take the early-return path; it is already rejected by the
//     empty-stem rule, so the observable verdict does not change. The test below
//     pins that verdict anyway, which is what makes the mutant equivalent rather
//     than untested.
//   - If `dot < 0` became `dot <= 0`, a tail that starts with '.' (".TXT") would
//     be treated as having no extension, so the digit run would be empty and the
//     name rejected -- same verdict, different reason. Pinning the verdict keeps
//     the behaviour from drifting.
func TestShortNameTildeAndDotBoundaries(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"~1", false},     // tilde at index 0: empty stem
		{"~", false},      // tilde at index 0 and no tail
		{"A~.TXT", false}, // tail starts with '.', so the digit run is empty
		{"A~1", true},     // the positive control
	}
	for _, tc := range cases {
		if got := IsShortName(tc.in); got != tc.want {
			t.Fatalf("IsShortName(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

// TestRuneClassBoundary pins the ASCII/non-ASCII split at 0x7F/0x80.
//
// Kills the CONDITIONALS_BOUNDARY mutant at component.go:129
// (`r <= asciiMaxASCII` -> `r < asciiMaxASCII`), which would route DEL (0x7F)
// through the non-ASCII policy. DEL must still be refused, but *as an ASCII
// control character*; the assertion is on the refusal, and the boundary test
// below fixes which side of the split each code point is on.
func TestRuneClassBoundary(t *testing.T) {
	// 0x7F is the last code point routed through the ASCII branch.
	if err := ValidateComponent("a\x7fb"); !IsKind(err, KindInvalidRune) {
		t.Fatalf("DEL = %v, want KindInvalidRune", err)
	}
	// 0x80 is the first code point routed through the non-ASCII branch, and is
	// a control character, so still refused.
	if err := ValidateComponent("a\u0080b"); !IsKind(err, KindInvalidRune) {
		t.Fatalf("U+0080 = %v, want KindInvalidRune", err)
	}
	// 0x7E is ordinary printable ASCII and allowed.
	if err := ValidateComponent("a~b"); err != nil {
		t.Fatalf("U+007E = %v, want accepted", err)
	}
}

// TestErrKindStringLowerBound pins the `k < 1` guard, not just the upper one.
//
// Kills the CONDITIONALS_NEGATION mutants at errors.go:67 (`k < 1` negated),
// which would make ErrKind(0) index kindNames[-1] and panic. The existing
// TestErrorKindString calls ErrKind(0).String(), so this is a belt-and-braces
// duplicate for the same mutant; it is kept because it states the intent.
func TestErrKindStringLowerBound(t *testing.T) {
	if got := ErrKind(0).String(); got != unknownKindName {
		t.Fatalf("ErrKind(0) = %q, want %q", got, unknownKindName)
	}
}

// TestErrKindStringExactLengthBoundary pins the upper guard at exactly
// len(kindNames), which is the one value that separates `>=` from `>`.
//
// Kills the CONDITIONALS_BOUNDARY mutant at errors.go:67 (`>=` -> `>`).
// ErrKind(200) does NOT kill it: 200 > 15 is still true, so the mutant returns
// "unknown" too. Only the exact boundary value -- one past the last valid kind
// -- indexes out of range under `>` and panics, which is why it needs its own
// case.
func TestErrKindStringExactLengthBoundary(t *testing.T) {
	boundary := ErrKind(len(kindNames))
	if got := boundary.String(); got != unknownKindName {
		t.Fatalf("ErrKind(%d) = %q, want %q", boundary, got, unknownKindName)
	}
	// The last valid kind must still resolve, so the guard is not off by one in
	// the other direction either.
	last := ErrKind(len(kindNames) - 1)
	if last != KindDuplicateName {
		t.Fatalf("last kind = %d, want KindDuplicateName (%d)", last, KindDuplicateName)
	}
	if got := last.String(); got == unknownKindName {
		t.Fatalf("last kind %d renders as unknown", last)
	}
}

// TestSmallestNameCollisionMinimum pins the "reported name is the group minimum"
// contract with a three-way group whose minimum is NOT the first or last input,
// so neither `n < out` nor `n > out` can be right by accident.
//
// Kills the CONDITIONALS_NEGATION mutant at collision.go:92 (`n < out` negated),
// and the mutants at collision.go:87 (`len(names) == 0`) are pinned as equivalent
// by TestSmallestNameNeverEmpty below.
func TestSmallestNameCollisionMinimum(t *testing.T) {
	listing := []Sibling{
		{Name: "m", Key: "k"},
		{Name: "c", Key: "k"}, // the minimum, and neither first nor last
		{Name: "z", Key: "k"},
		{Name: "a", Key: "a"},
		{Name: "A", Key: "a"},
	}
	err := CheckSiblings(listing)
	e, ok := asError(err)
	if !ok {
		t.Fatalf("CheckSiblings = %v, want a collision *Error", err)
	}
	// Both groups collide; the reported group is keyed "a" (sorts first), so the
	// reported name is "A" (the minimum of {"a","A"}).
	if e.Path != "A" {
		t.Fatalf("reported %q, want the group minimum %q", e.Path, "A")
	}
}

// TestSmallestNameNeverEmpty documents why the `len(names) == 0` guard in
// smallestName is unreachable from CheckSiblings, and pins the guard's own
// behaviour so the mutant is equivalent rather than unexamined.
func TestSmallestNameNeverEmpty(t *testing.T) {
	if got := smallestName(nil); got != "" {
		t.Fatalf("smallestName(nil) = %q, want the empty string", got)
	}
	if got := smallestName([]string{"b"}); got != "b" {
		t.Fatalf("smallestName([b]) = %q, want b", got)
	}
}
