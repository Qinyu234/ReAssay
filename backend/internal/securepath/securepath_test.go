package securepath

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf8"
)

// ---------------------------------------------------------------------------
// Component rule ordering and option behaviour
// ---------------------------------------------------------------------------
//
// The corpus test (invariant_test.go) owns the hazard table. This file owns the
// rules that are easier to state as focused cases: option overrides, rule
// ordering, error plumbing, and the collision helpers.

func TestComponentRuleOrdering(t *testing.T) {
	// The reported kind depends on which rule fires first, and callers branch on
	// the kind. These cases pin that ordering explicitly.
	cases := []struct {
		name string
		in   string
		want ErrKind
	}{
		// shape beats everything: empty/length/dot/separator/trailing
		{"empty first", "", KindEmpty},
		// separator is a shape rule and beats the dot rule, because "a/b" is not
		// a bare component at all
		{"separator before dot", "./a", KindSeparator},
		// separator before colon, because a separator is never a filename char
		{"separator before colon", "a/b:c", KindSeparator},
		// reserved before colon, so "CON:stream" reads as a device
		{"reserved before colon", "CON:x", KindReservedName},
		// reserved is checked before colon, so "CON:stream" reads as a device
		{"reserved before colon", "CON:x", KindReservedName},
		// reserved and 8.3 alias shapes are mutually exclusive on one name: the
		// reserved rule strips at the first '.' or ':', while an alias needs a
		// dot-free stem and a pure-digit tail. "CON~1" therefore reports the
		// alias shape, because its base "CON~1" is not a device name.
		{"alias wins when base is not a device", "CON~1", KindShortName},
		// trailing dot before reserved, because NTFS aliases the name first
		{"trailing before reserved", "NUL.", KindTrailingDotSpace},
		// colon before short name and runes
		{"colon before runes", "a\x01b:c", KindColon},
		// short name before runes: the control byte sits in the extension, which
		// the alias rule allows (1..3 characters, no dot)
		{"short name before runes", "ABC~1.\x01", KindShortName},
		// runes before blocked names
		{"runes before blocked", ".git\x01", KindInvalidRune},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateComponent(tc.in); !IsKind(err, tc.want) {
				t.Fatalf("ValidateComponent(%q) = %v, want %s", tc.in, err, tc.want)
			}
		})
	}
}

func TestEmojiRefused(t *testing.T) {
	// Emoji are printable symbols; the default policy admits letters, digits,
	// marks and punctuation only, so this must be refused.
	if err := ValidateComponent("🎉.txt"); !IsKind(err, KindInvalidRune) {
		t.Fatalf("emoji = %v, want KindInvalidRune", err)
	}
	// The opt-out admits them, because it only requires printability.
	if err := ValidateComponentOpts("🎉.txt", Options{AllowNonASCII: true}); err != nil {
		t.Fatalf("emoji with AllowNonASCII = %v, want accepted", err)
	}
}

func TestOptionsBlockedNamesOverride(t *testing.T) {
	// An empty non-nil slice disables the deny list.
	if err := ValidateComponentOpts(".git", Options{BlockedNames: []string{}}); err != nil {
		t.Fatalf(".git with an empty deny list = %v, want accepted", err)
	}
	// A nil slice keeps the default.
	if err := ValidateComponentOpts(".git", Options{BlockedNames: nil}); err == nil {
		t.Fatal(".git with the default deny list must be refused")
	}
	// A custom list replaces rather than extends the default.
	opts := Options{BlockedNames: []string{"secrets"}}
	if err := ValidateComponentOpts("secrets", opts); !IsKind(err, KindBlockedName) {
		t.Fatalf("custom blocked name = %v, want KindBlockedName", err)
	}
	if err := ValidateComponentOpts(".git", opts); err != nil {
		t.Fatalf(".git with a custom list = %v, want accepted (list replaced)", err)
	}
}

func TestOptionsAllowReserved(t *testing.T) {
	if err := ValidateComponentOpts("CON", Options{AllowReserved: true}); err != nil {
		t.Fatalf("CON with AllowReserved = %v, want accepted", err)
	}
	// Other rules still apply.
	if err := ValidateComponentOpts("CON.", Options{AllowReserved: true}); !IsKind(err, KindTrailingDotSpace) {
		t.Fatalf("CON. with AllowReserved = %v, want KindTrailingDotSpace", err)
	}
}

func TestOptionsAllowShortNames(t *testing.T) {
	if err := ValidateComponentOpts("FOO~1.TXT", Options{AllowShortNames: true}); err != nil {
		t.Fatalf("short name with AllowShortNames = %v, want accepted", err)
	}
}

func TestOptionsAllowNonASCIIStillRefusesControl(t *testing.T) {
	// The opt-out must not become a hole: control, space and format runes stay
	// refused under the wide policy.
	cases := map[string]string{
		"control":          "a\x01b",
		"zero width space": "a\u200Bb",
		"nbsp":             "a\u00A0b",
		"RTL override":     "a\u202Eb",
		"BOM":              "a\uFEFFb",
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if err := ValidateComponentOpts(in, Options{AllowNonASCII: true}); !IsKind(err, KindInvalidRune) {
				t.Fatalf("%q with AllowNonASCII = %v, want KindInvalidRune", in, err)
			}
		})
	}
}

func TestLongNamesBoundary(t *testing.T) {
	// 255 bytes is the NTFS component limit and must pass; 256 must fail.
	ok := strings.Repeat("a", MaxComponentLen)
	if err := ValidateComponent(ok); err != nil {
		t.Fatalf("255-byte component = %v, want accepted", err)
	}
	if err := ValidateComponent(ok + "a"); !IsKind(err, KindTooLong) {
		t.Fatalf("256-byte component = %v, want KindTooLong", err)
	}
	// The limit is overridable.
	if err := ValidateComponentOpts(ok+"a", Options{MaxComponent: 300}); err != nil {
		t.Fatalf("with a raised limit = %v, want accepted", err)
	}
	// The override is also a hard boundary, not "at least": a name of exactly the
	// override length passes and one byte more fails. Without this pair, a mutant
	// that changed > to >= in the length check would still be killed only by the
	// default-limit case, and a mutant that changed the *comparison direction* of
	// the override path would survive.
	override := 10
	exact := strings.Repeat("a", override)
	if err := ValidateComponentOpts(exact, Options{MaxComponent: override}); err != nil {
		t.Fatalf("component of exactly the override length = %v, want accepted", err)
	}
	if err := ValidateComponentOpts(exact+"a", Options{MaxComponent: override}); !IsKind(err, KindTooLong) {
		t.Fatalf("component one byte over the override = %v, want KindTooLong", err)
	}
}

func TestValidateRelativePathLength(t *testing.T) {
	part := strings.Repeat("a", 60)
	long := strings.Join([]string{part, part, part, part, part}, "/") // 304 bytes
	if err := ValidateRelative(long); !IsKind(err, KindTooLong) {
		t.Fatalf("long path = %v, want KindTooLong", err)
	}
	if err := ValidateRelativeOpts(long, Options{MaxPath: 400}); err != nil {
		t.Fatalf("long path with raised limit = %v, want accepted", err)
	}
}

func TestValidateRelativeBackslashNormalised(t *testing.T) {
	// A Windows-style relative path is judged element by element, so traversal
	// hidden behind backslashes is still caught.
	if err := ValidateRelative(`a\b\c`); err != nil {
		t.Fatalf(`ValidateRelative("a\b\c") = %v, want accepted`, err)
	}
	if err := ValidateRelative(`a\..\..\b`); !IsKind(err, KindDot) {
		t.Fatalf("backslash traversal = %v, want KindDot", err)
	}
}

// ---------------------------------------------------------------------------
// IsShortName
// ---------------------------------------------------------------------------

func TestIsShortName(t *testing.T) {
	short := []string{"A~1", "ABCDEF~1", "ABC~12", "ABCDEF~1.TXT", "ABC~1.a", "ABC~1.abc"}
	for _, s := range short {
		if !IsShortName(s) {
			t.Fatalf("IsShortName(%q) = false, want true", s)
		}
	}
	long := []string{
		"ABCDEFG~1",     // 7-character stem
		"~1",            // empty stem
		"A.B~1",         // dot in stem
		"A~",            // no digits
		"A~A",           // non-digit
		"A~0",           // zero is not a generated alias
		"A~1.TXTX",      // extension too long
		"A~1.T.X",       // two dots
		"A~1x",          // digits then non-digit
		"plain.txt",     // no tilde
		"",              // empty
		"TOOLONGSTEM~1", // 12-character stem
	}
	for _, s := range long {
		if IsShortName(s) {
			t.Fatalf("IsShortName(%q) = true, want false", s)
		}
	}
}

// ---------------------------------------------------------------------------
// Collision helpers
// ---------------------------------------------------------------------------

// equalFold is the fold used throughout the tests.
func equalFold(s string) string { return strings.ToLower(s) }

func TestCheckSiblingsClean(t *testing.T) {
	got := CheckSiblings([]Sibling{
		{Name: "a.txt", Key: equalFold("a.txt")},
		{Name: "b.txt", Key: equalFold("b.txt")},
		{Name: "c", Key: equalFold("c")},
	})
	if got != nil {
		t.Fatalf("CheckSiblings = %v, want nil", got)
	}
}

func TestCheckSiblingsCaseCollision(t *testing.T) {
	err := CheckSiblings([]Sibling{
		{Name: "Readme.md", Key: equalFold("Readme.md")},
		{Name: "README.md", Key: equalFold("README.md")},
	})
	if !IsKind(err, KindCaseCollision) {
		t.Fatalf("kind = %v, want KindCaseCollision", err)
	}
	// The reported name must be the lexicographically smallest of the group.
	if e, _ := asError(err); e.Path != "README.md" {
		t.Fatalf("reported name = %q, want README.md (smallest)", e.Path)
	}
}

func TestCheckSiblingsExactDuplicate(t *testing.T) {
	err := CheckSiblings([]Sibling{
		{Name: "a.txt", Key: equalFold("a.txt")},
		{Name: "a.txt", Key: equalFold("a.txt")},
	})
	if !IsKind(err, KindDuplicateName) {
		t.Fatalf("kind = %v, want KindDuplicateName", err)
	}
}

func TestCheckSiblingsEmptyAndSingle(t *testing.T) {
	// Total functions: an empty listing and a one-element listing are clean.
	for _, listing := range [][]Sibling{nil, {}, {{Name: "a", Key: "a"}}} {
		if err := CheckSiblings(listing); err != nil {
			t.Fatalf("CheckSiblings(%v) = %v, want nil", listing, err)
		}
	}
}

// TestCheckSiblingsNilByteInKey is the regression test for a panic fuzzing found:
// a directory entry whose *key* contains a NUL byte. The old implementation
// packed (key, smallest-name) into one NUL-separated string and split it back
// apart, so a NUL inside the key produced an empty key and allEqual indexed an
// empty slice.
func TestCheckSiblingsNilByteInKey(t *testing.T) {
	cases := [][]Sibling{
		{{Name: "a", Key: "a\x00b"}, {Name: "c", Key: "a\x00b"}},
		{{Name: "a\x00b", Key: "\x00"}, {Name: "c", Key: "\x00"}},
		{{Name: "\x00", Key: "\x00"}, {Name: "\x00", Key: "\x00"}},
	}
	for i, listing := range cases {
		err := CheckSiblings(listing)
		if err == nil {
			t.Fatalf("case %d: CheckSiblings = nil, want a collision", i)
		}
		if _, ok := asError(err); !ok {
			t.Fatalf("case %d: error is not an *Error: %T", i, err)
		}
	}
}

func TestCheckSiblingsIsOrderIndependent(t *testing.T) {
	set := []Sibling{
		{Name: "b.txt", Key: "b.txt"},
		{Name: "B.TXT", Key: "b.txt"},
		{Name: "a.txt", Key: "a.txt"},
		{Name: "A.TXT", Key: "a.txt"},
	}
	first := CheckSiblings(set).Error()

	reversed := make([]Sibling, 0, len(set))
	for i := len(set) - 1; i >= 0; i-- {
		reversed = append(reversed, set[i])
	}
	if second := CheckSiblings(reversed).Error(); first != second {
		t.Fatalf("verdict depends on listing order:\n  %s\n  %s", first, second)
	}
}

func TestCheckSiblingsReportsFirstGroupByKey(t *testing.T) {
	// Two independent colliding groups; the reported one must be the group whose
	// folded key sorts first, regardless of input order.
	listing := []Sibling{
		{Name: "z", Key: "z"},
		{Name: "Z", Key: "z"},
		{Name: "a", Key: "a"},
		{Name: "A", Key: "a"},
	}
	err := CheckSiblings(listing)
	e, ok := asError(err)
	if !ok {
		t.Fatalf("not an *Error: %T", err)
	}
	if !strings.Contains(e.Detail, `"a"`) {
		t.Fatalf("detail = %q, want the group keyed %q", e.Detail, "a")
	}
}

// TestCheckSiblingsTieBreakIsNotReversed pins the *direction* of the group
// ordering, which the "a before z" case above cannot distinguish from its
// reverse: both orderings report group "a" only because "a" < "z" happens to be
// the expected answer either way. Flipping the comparator in the sort would still
// pass that test, so the tie-break is pinned here with a group whose key sorts
// LAST, where a reversed comparator reports it and a correct one does not.
func TestCheckSiblingsTieBreakIsNotReversed(t *testing.T) {
	// Insertion order deliberately puts the later key first, so neither map
	// iteration order nor input order can supply the right answer by accident.
	listing := []Sibling{
		{Name: "z1", Key: "z"},
		{Name: "z2", Key: "z"},
		{Name: "m1", Key: "m"},
		{Name: "m2", Key: "m"},
	}
	e, ok := asError(CheckSiblings(listing))
	if !ok {
		t.Fatalf("expected a collision error, got %v", e)
	}
	if !strings.Contains(e.Detail, `"m"`) {
		t.Fatalf("detail = %q, want the key %q reported (the smallest colliding key)", e.Detail, "m")
	}
	if strings.Contains(e.Detail, `"z"`) {
		t.Fatalf("detail = %q reports the largest key; the sort comparator is reversed", e.Detail)
	}
}

func TestCheckNoCollision(t *testing.T) {
	existing := []Sibling{
		{Name: "Readme.md", Key: equalFold("Readme.md")},
		{Name: "src", Key: equalFold("src")},
	}
	if err := CheckNoCollision("other.txt", existing, equalFold); err != nil {
		t.Fatalf("distinct name = %v, want accepted", err)
	}
	if err := CheckNoCollision("readme.MD", existing, equalFold); !IsKind(err, KindCaseCollision) {
		t.Fatalf("case variant = %v, want KindCaseCollision", err)
	}
	if err := CheckNoCollision("Readme.md", existing, equalFold); !IsKind(err, KindDuplicateName) {
		t.Fatalf("exact duplicate = %v, want KindDuplicateName", err)
	}
	// A nil fold means exact match only, against a raw (unfolded) listing.
	raw := []Sibling{{Name: "Readme.md", Key: "Readme.md"}}
	if err := CheckNoCollision("readme.md", raw, nil); err != nil {
		t.Fatalf("case variant with nil fold = %v, want accepted (exact match only)", err)
	}
	if err := CheckNoCollision("Readme.md", raw, nil); !IsKind(err, KindDuplicateName) {
		t.Fatalf("exact duplicate with nil fold = %v, want KindDuplicateName", err)
	}
	// The candidate is validated first, so a hazardous name is rejected even
	// when the directory is empty.
	if err := CheckNoCollision("CON", nil, equalFold); !IsKind(err, KindReservedName) {
		t.Fatalf("reserved candidate = %v, want KindReservedName", err)
	}
}

// TestCheckNoCollisionFoldsBothSides pins the hardening: an unfolded
// Sibling.Key must not defeat the check when a fold is supplied.
func TestCheckNoCollisionFoldsBothSides(t *testing.T) {
	unfolded := []Sibling{{Name: "Readme.md", Key: "Readme.md"}}
	if err := CheckNoCollision("readme.md", unfolded, equalFold); !IsKind(err, KindCaseCollision) {
		t.Fatalf("unfolded sibling key = %v, want KindCaseCollision", err)
	}
}

// ---------------------------------------------------------------------------
// Error plumbing
// ---------------------------------------------------------------------------

func TestErrorKindString(t *testing.T) {
	// Every kind must render a distinct non-"unknown" string; a mutation that
	// collapsed two cases would otherwise pass unnoticed.
	seen := make(map[string]ErrKind)
	for k := KindEmpty; k <= KindDuplicateName; k++ {
		s := k.String()
		if s == unknownKindName {
			t.Fatalf("kind %d renders as unknown", k)
		}
		if prev, dup := seen[s]; dup {
			t.Fatalf("kinds %d and %d both render as %q", prev, k, s)
		}
		seen[s] = k
	}
	if ErrKind(0).String() != unknownKindName {
		t.Fatalf("ErrKind(0) = %q, want unknown", ErrKind(0).String())
	}
	if ErrKind(200).String() != unknownKindName {
		t.Fatalf("ErrKind(200) = %q, want unknown", ErrKind(200).String())
	}
}

func TestErrorFormatting(t *testing.T) {
	withDetail := &Error{Kind: KindColon, Path: "a:b", Detail: "colon at 1"}
	got := withDetail.Error()
	for _, want := range []string{"colon", "a:b", "colon at 1"} {
		if !strings.Contains(got, want) {
			t.Fatalf("Error() = %q, want it to contain %q", got, want)
		}
	}
	noDetail := &Error{Kind: KindEmpty, Path: ""}
	if strings.Contains(noDetail.Error(), "(") {
		t.Fatalf("Error() without detail = %q, want no parenthesised detail", noDetail.Error())
	}
}

func TestIsKindOnForeignError(t *testing.T) {
	if IsKind(errors.New("nope"), KindEmpty) {
		t.Fatal("IsKind on a non-*Error must be false")
	}
	if IsKind(nil, KindEmpty) {
		t.Fatal("IsKind(nil) must be false")
	}
	if _, ok := asError(errors.New("nope")); ok {
		t.Fatal("asError on a non-*Error must report false")
	}
	// A wrapped *Error is still recognised.
	wrapped := errors.Join(errors.New("context"), newError(KindEmpty, "", "x"))
	if !IsKind(wrapped, KindEmpty) {
		t.Fatal("IsKind must see through wrapping")
	}
}

// ---------------------------------------------------------------------------
// Containment helper self-test
// ---------------------------------------------------------------------------

func TestCheckContainmentDetectsEscapes(t *testing.T) {
	// The invariant function itself must be correct, or every test that relies on
	// it is vacuous. These are inputs the validator refuses; CheckContainment must
	// independently flag them as escapes.
	escapes := []string{
		"../x",
		"..",
		"/etc/passwd",
		"a/../../b",
		`..\x`,
	}
	for _, p := range escapes {
		if v := CheckContainment(p); v.Inside {
			t.Fatalf("CheckContainment(%q) = inside, want escape", p)
		}
	}
	// And it must not false-positive on benign paths.
	safe := []string{"a", "a/b", "a/b/c.txt", "名前/ファイル.txt"}
	for _, p := range safe {
		if v := CheckContainment(p); !v.Inside {
			t.Fatalf("CheckContainment(%q) = escape, want inside", p)
		}
	}
	// The boundary case: a sibling directory with the root as a string prefix
	// must not be considered inside.
	v := CheckContainment("../workspace-evil/x")
	if v.Inside {
		t.Fatalf("prefix-sibling %q wrongly considered contained", v.Joined)
	}
}

func TestSanitizeName(t *testing.T) {
	cases := map[string]string{
		"":        "empty",
		"abc":     "abc",
		"a/b.c-d": "a/b.c-d",
		"a\x00b":  "a\\x00b",
		"文":       "\\u6587",
	}
	for in, want := range cases {
		if got := sanitizeName(in); got != want {
			t.Fatalf("sanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCorpusInputsAreValidUTF8WhereClaimed(t *testing.T) {
	// Every accepted corpus row must be valid UTF-8: the rune policy iterates
	// runes, and an accepted invalid sequence would mean the decoder silently
	// substituted U+FFFD, changing the string handed to the OS.
	for _, tc := range allCorpusCases() {
		if tc.Want != nil {
			continue
		}
		if !utf8.ValidString(tc.Input) {
			t.Fatalf("accepted corpus row %q is not valid UTF-8", tc.Input)
		}
	}
}
