package securepath

import (
	"strings"
	"testing"
)

func TestMaxPathBoundary(t *testing.T) {
	limit := 20

	exact := strings.Repeat("a", limit)
	if err := ValidateRelativeOpts(exact, Options{MaxPath: limit}); err != nil {
		t.Fatalf("path of exactly %d bytes = %v, want accepted", limit, err)
	}

	if err := ValidateRelativeOpts(exact+"a", Options{MaxPath: limit}); !IsKind(err, KindTooLong) {
		t.Fatalf("path of %d bytes = %v, want KindTooLong", limit+1, err)
	}
}

func TestDriveLetterBoundary(t *testing.T) {
	cases := []struct {
		in   string
		kind ErrKind
	}{
		{"C:", KindAbsolute},
		{"c:", KindAbsolute},
		{"C:x", KindAbsolute},
		{"1:", KindColon},
		{"C", 0},
		{"CC:", KindColon},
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

func TestASCIILetterBoundary(t *testing.T) {
	for _, c := range "azAZmM" {
		if !isASCIILetter(byte(c)) {
			t.Fatalf("isASCIILetter(%q) = false, want true", c)
		}
	}

	for _, c := range []byte{'`', '{', '@', '[', '0', '9', 0x7F, 0x80} {
		if isASCIILetter(c) {
			t.Fatalf("isASCIILetter(0x%02X) = true, want false", c)
		}
	}
}

func TestAliasDigitWidth(t *testing.T) {
	short := []string{"A~1", "A~9", "A~10", "A~99", "A~123", "A~1234567890", "AB~1.TXT"}
	for _, s := range short {
		if !IsShortName(s) {
			t.Fatalf("IsShortName(%q) = false, want true", s)
		}
	}
	notShort := []string{
		"A~0",
		"A~01",
		"A~",
		"A~x",
		"A~1x",
		"A~1.2.3",
		"A~1.2345",
	}
	for _, s := range notShort {
		if IsShortName(s) {
			t.Fatalf("IsShortName(%q) = true, want false", s)
		}
	}
}

func TestReservedNameWithoutExtension(t *testing.T) {

	for _, name := range []string{"CON", "con", "NUL", "COM1", "LPT9"} {
		if err := ValidateComponent(name); !IsKind(err, KindReservedName) {
			t.Fatalf("ValidateComponent(%q) = %v, want KindReservedName", name, err)
		}
	}

	if err := ValidateComponent(".CON"); err != nil {
		t.Fatalf(`ValidateComponent(".CON") = %v, want accepted (base is empty)`, err)
	}

	if err := ValidateComponent("x.CON"); err != nil {
		t.Fatalf(`ValidateComponent("x.CON") = %v, want accepted (base is "x")`, err)
	}
}

func TestShortNameTildeAndDotBoundaries(t *testing.T) {
	cases := []struct {
		in   string
		want bool
	}{
		{"~1", false},
		{"~", false},
		{"A~.TXT", false},
		{"A~1", true},
	}
	for _, tc := range cases {
		if got := IsShortName(tc.in); got != tc.want {
			t.Fatalf("IsShortName(%q) = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestRuneClassBoundary(t *testing.T) {

	if err := ValidateComponent("a\x7fb"); !IsKind(err, KindInvalidRune) {
		t.Fatalf("DEL = %v, want KindInvalidRune", err)
	}

	if err := ValidateComponent("a\u0080b"); !IsKind(err, KindInvalidRune) {
		t.Fatalf("U+0080 = %v, want KindInvalidRune", err)
	}

	if err := ValidateComponent("a~b"); err != nil {
		t.Fatalf("U+007E = %v, want accepted", err)
	}
}

func TestErrKindStringLowerBound(t *testing.T) {
	if got := ErrKind(0).String(); got != unknownKindName {
		t.Fatalf("ErrKind(0) = %q, want %q", got, unknownKindName)
	}
}

func TestErrKindStringExactLengthBoundary(t *testing.T) {
	boundary := ErrKind(len(kindNames))
	if got := boundary.String(); got != unknownKindName {
		t.Fatalf("ErrKind(%d) = %q, want %q", boundary, got, unknownKindName)
	}

	last := ErrKind(len(kindNames) - 1)
	if last != KindDuplicateName {
		t.Fatalf("last kind = %d, want KindDuplicateName (%d)", last, KindDuplicateName)
	}
	if got := last.String(); got == unknownKindName {
		t.Fatalf("last kind %d renders as unknown", last)
	}
}

func TestSmallestNameCollisionMinimum(t *testing.T) {
	listing := []Sibling{
		{Name: "m", Key: "k"},
		{Name: "c", Key: "k"},
		{Name: "z", Key: "k"},
		{Name: "a", Key: "a"},
		{Name: "A", Key: "a"},
	}
	err := CheckSiblings(listing)
	e, ok := asError(err)
	if !ok {
		t.Fatalf("CheckSiblings = %v, want a collision *Error", err)
	}

	if e.Path != "A" {
		t.Fatalf("reported %q, want the group minimum %q", e.Path, "A")
	}
}

func TestSmallestNameNeverEmpty(t *testing.T) {
	if got := smallestName(nil); got != "" {
		t.Fatalf("smallestName(nil) = %q, want the empty string", got)
	}
	if got := smallestName([]string{"b"}); got != "b" {
		t.Fatalf("smallestName([b]) = %q, want b", got)
	}
}
