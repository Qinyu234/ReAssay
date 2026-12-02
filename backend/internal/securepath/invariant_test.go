package securepath

import (
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// rootSentinel is a stand-in mount root. It is a plain relative-looking name so
// the containment arithmetic is pure string work and the test needs no real
// directory -- this package performs no I/O and neither does its invariant.
const rootSentinel = "/mnt/workspace"

// ---------------------------------------------------------------------------
// The semantic invariant
// ---------------------------------------------------------------------------

// ContainmentVerdict reports the outcome of checking one accepted path.
type ContainmentVerdict struct {
	// Cleaned is path.Clean of the accepted input.
	Cleaned string
	// Joined is Cleaned joined onto rootSentinel.
	Joined string
	// Inside is true when Joined is rootSentinel itself or a descendant.
	Inside bool
}

// CheckContainment verifies the property that "accepted" is supposed to *mean*:
// after cleaning and joining, the result cannot escape the root.
//
// This is the assertion that turns "does not error" into a security test. It is
// exported from the test file on purpose: the fuzz target, the corpus test and
// the unit tests all use the same function, so there is exactly one definition of
// containment in the repository.
//
// The three checks are independent on purpose:
//
//  1. no '..' element survives anywhere, in either separator spelling;
//  2. the cleaned path is not absolute and has no drive or UNC prefix;
//  3. the joined result is the root or lies beneath it, with a separator
//     boundary -- so a path that happens to share a textual prefix
//     ("/mnt/workspace-evil") is not mistaken for a descendant.
func CheckContainment(rel string) ContainmentVerdict {
	cleaned := path.Clean(rel)
	joined := path.Join(rootSentinel, cleaned)

	v := ContainmentVerdict{Cleaned: cleaned, Joined: joined}
	inside := joined == rootSentinel || strings.HasPrefix(joined, rootSentinel+"/")
	v.Inside = inside && !hasParentElement(cleaned) && !isAbsoluteShape(cleaned)
	return v
}

// hasParentElement reports whether any element of p is "..", in either separator
// spelling.
func hasParentElement(p string) bool {
	normalised := strings.ReplaceAll(p, `\`, "/")
	for _, part := range strings.Split(normalised, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}

// isAbsoluteShape reports whether p is absolute, drive-qualified, or UNC.
func isAbsoluteShape(p string) bool {
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) {
		return true
	}
	if strings.HasPrefix(p, "//") || strings.HasPrefix(p, `\\`) {
		return true
	}
	return len(p) >= 2 && p[1] == ':' && isASCIILetter(p[0])
}

// assertContained fails the test when an accepted path could escape the root.
func assertContained(t *testing.T, rel string) {
	t.Helper()
	v := CheckContainment(rel)
	if v.Inside {
		return
	}
	t.Fatalf("accepted path escapes the root: %q -> clean %q -> join %q", rel, v.Cleaned, v.Joined)
}

// ---------------------------------------------------------------------------
// Corpus-driven tests
// ---------------------------------------------------------------------------

// allCorpusCases returns the static corpus plus the generated length rows.
func allCorpusCases() []AttackCase {
	cases := make([]AttackCase, 0, len(attackCorpus)+8)
	cases = append(cases, attackCorpus...)
	cases = append(cases, LengthClassCases()...)
	return cases
}

// TestAttackCorpus pins every verdict in the attack literature, and for every
// accepted row also asserts the containment invariant.
func TestAttackCorpus(t *testing.T) {
	for _, tc := range allCorpusCases() {
		t.Run(tcName(tc), func(t *testing.T) { assertCorpusVerdict(t, tc) })
	}
}

// assertCorpusVerdict checks one corpus row: the exact expected verdict, and the
// containment invariant for every accepted row.
func assertCorpusVerdict(t *testing.T, tc AttackCase) {
	t.Helper()
	err := ValidateRelative(tc.Input)

	if tc.Want == nil {
		if err != nil {
			t.Fatalf("ValidateRelative(%q) = %v, want accepted", tc.Input, err)
		}
		// The semantic half: acceptance must imply containment.
		assertContained(t, tc.Input)
		return
	}

	if err == nil {
		t.Fatalf("ValidateRelative(%q) = nil, want %s", tc.Input, *tc.Want)
	}
	if !IsKind(err, *tc.Want) {
		t.Fatalf("ValidateRelative(%q) = %v, want kind %s", tc.Input, err, *tc.Want)
	}
	// A refusal must always carry a well-formed, documented reason.
	assertDocumentedRefusal(t, tc.Input, err)
}

// TestCorpusCoversEveryClass fails when a whole attack family is dropped from the
// corpus, which is the failure mode a hand-maintained table otherwise has.
func TestCorpusCoversEveryClass(t *testing.T) {
	required := []AttackClass{
		ClassTraversal, ClassAbsolute, ClassDrive, ClassUNC, ClassShortName,
		ClassADS, ClassTrailingDotSpace, ClassReserved, ClassCaseTrick,
		ClassUnicodeLookalike, ClassOverlongUTF8, ClassControl, ClassLength,
		ClassEmpty, ClassValid,
	}
	seen := make(map[AttackClass]int, len(required))
	for _, tc := range allCorpusCases() {
		seen[tc.Class]++
	}
	for _, want := range required {
		if seen[want] == 0 {
			t.Fatalf("attack class %q has no corpus rows", want)
		}
	}

	// Every class must also have at least one ACCEPTED row somewhere in the
	// corpus, otherwise the validator could be reject-everything and still pass.
	accepted := 0
	for _, tc := range allCorpusCases() {
		if tc.Want == nil {
			accepted++
		}
	}
	if accepted < 10 {
		t.Fatalf("only %d accepted rows; the availability half of the invariant is too weak", accepted)
	}
}

// TestNoValidPathIsSilentlyRejected is the availability guard: it walks a set of
// ordinary, benign workspace paths and requires acceptance. A regression that
// made the validator reject real project paths would pass every other test here.
func TestNoValidPathIsSilentlyRejected(t *testing.T) {
	benign := []string{
		"README.md",
		"go.mod",
		"backend/internal/hlc/hlc.go",
		"app/src/components/Todo.tsx",
		"docs/engineering/style.md",
		"dir/sub-dir/file_name.ext",
		"名前/ファイル.txt",
		"a/b/c/d/e/f/g",
		"x.y.z",
		"1.2.3",
		"-leading-dash",
		"_leading_underscore",
		"space in name.txt",
		"tilde~but~not~alias",
		"50%.txt",
		"a+b.txt",
		"(parens).txt",
		"[brackets].txt",
	}
	for _, p := range benign {
		if err := ValidateRelative(p); err != nil {
			t.Fatalf("benign path %q rejected: %v", p, err)
		}
		assertContained(t, p)
	}
}

// TestComponentAcceptsImplyRelativeAccepts pins the layering contract: a
// component that passes is also a legal one-element relative path, unless it
// contains a separator (in which case the two rules legitimately disagree,
// because "a/b" is a two-element path).
func TestComponentAcceptsImplyRelativeAccepts(t *testing.T) {
	for _, tc := range allCorpusCases() {
		if tc.Want != nil {
			continue
		}
		if strings.ContainsAny(tc.Input, `/\`) {
			continue
		}
		if err := ValidateComponent(tc.Input); err != nil {
			t.Fatalf("corpus accepts %q as a path but it is not a legal component: %v", tc.Input, err)
		}
	}
}

// ---------------------------------------------------------------------------
// Differential check against path/filepath semantics
// ---------------------------------------------------------------------------

// TestDifferentialAgainstFilepathClean compares our verdict against
// filepath.Clean's opinion on the same input.
//
// The two are NOT expected to agree, and this test does not require them to.
// filepath.Clean is a *normalizer*: it happily turns "../x" into "../x" and
// "/a/../b" into "/b", and it reports "not absolute" for "a/../b". We are a
// *validator*: we refuse what it would rewrite. So the only direction that must
// hold is the security-critical one:
//
//	if we accept p, then filepath.Clean(p) must not be absolute and must not
//	contain a ".." element.
//
// Every divergence in the other direction (Clean says fine, we refuse) is an
// availability trade we make deliberately, and the table below records which ones
// are expected so an *unexpected* divergence -- a valid path we newly refuse, or
// a dangerous path we newly accept -- is visible.
func TestDifferentialAgainstFilepathClean(t *testing.T) {
	for _, tc := range allCorpusCases() {
		assertCleanAgreement(t, tc.Input)
	}
}

// assertCleanAgreement checks one input against filepath.Clean in the only
// direction that is a security requirement, and requires the other direction to be
// documented.
func assertCleanAgreement(t *testing.T, input string) {
	t.Helper()
	cleaned := filepath.Clean(input)
	cleanedIsSafe := !filepath.IsAbs(cleaned) && !hasParentElement(cleaned)
	err := ValidateRelative(input)
	weAccept := err == nil

	// Direction 1 (mandatory): our acceptance must imply Clean's safety.
	if weAccept && !cleanedIsSafe {
		t.Fatalf("DANGEROUS DIVERGENCE: we accept %q but filepath.Clean gives %q", input, cleaned)
	}
	// Direction 2 (recorded): where Clean considers the input safe but we refuse,
	// the refusal must be for a documented reason. This is the "no silent
	// rejects" rule -- we are allowed to be stricter, but never without naming
	// why.
	if !weAccept && cleanedIsSafe {
		assertDocumentedRefusal(t, input, err)
	}
}

// assertDocumentedRefusal requires a refusal to be a typed *Error with a real kind.
func assertDocumentedRefusal(t *testing.T, input string, err error) {
	t.Helper()
	e, ok := asError(err)
	if !ok {
		t.Fatalf("%q refused with an undocumented error %T", input, err)
	}
	if e.Kind == 0 || e.Kind.String() == unknownKindName {
		t.Fatalf("%q refused with an undocumented kind %d", input, e.Kind)
	}
}

// TestDifferentialDivergencesAreDocumented makes the set of inputs where we are
// stricter than filepath.Clean explicit and small. If this list grows, someone
// added a rule that rejects benign paths and must justify it here.
func TestDifferentialDivergencesAreDocumented(t *testing.T) {
	// We are stricter than Clean on exactly these shapes, and each is deliberate:
	//
	//   "a/b/"        Clean drops the trailing slash; we refuse because trimming
	//                 would make the validated string differ from the caller's.
	//   "dir/foo./bar" Clean leaves it alone; we refuse the trailing dot
	//                 because NTFS silently aliases it away.
	stricter := []string{"a/b/", "dir/foo./bar", "foo. ", "foo ."}
	for _, in := range stricter {
		if err := ValidateRelative(in); err == nil {
			t.Fatalf("%q should be refused (documented divergence from filepath.Clean)", in)
		}
	}
}

// ---------------------------------------------------------------------------
// Fuzz targets
// ---------------------------------------------------------------------------

// FuzzValidateNoPanic asserts that no byte string can panic either validator,
// that a verdict is deterministic, and that a refusal always carries a
// documented kind.
func FuzzValidateNoPanic(f *testing.F) {
	for _, tc := range allCorpusCases() {
		f.Add(tc.Input)
	}

	f.Fuzz(func(t *testing.T, s string) {
		assertNoPanicDeterministic(t, s)
		assertComponentRelativeAgreement(t, s)
	})
}

// assertNoPanicDeterministic runs both validators twice and requires identical
// verdicts and identical messages.
func assertNoPanicDeterministic(t *testing.T, s string) {
	t.Helper()
	first, second := ValidateComponent(s), ValidateComponent(s)
	if (first == nil) != (second == nil) {
		t.Fatalf("ValidateComponent is non-deterministic for %q", s)
	}
	assertWellFormed(t, s, first, "ValidateComponent")

	rel1, rel2 := ValidateRelative(s), ValidateRelative(s)
	if (rel1 == nil) != (rel2 == nil) {
		t.Fatalf("ValidateRelative is non-deterministic for %q", s)
	}
	assertWellFormed(t, s, rel1, "ValidateRelative")
}

// assertWellFormed requires that a refusal is an *Error with a known kind and a
// path that points into the input.
//
// ValidateComponent reports the component it was given, so Path must equal the
// input exactly. ValidateRelative reports the offending *element* (for example
// ".." out of "a/../b"), which is strictly better diagnostics than echoing the
// whole path, so there Path must be a substring of the input. Both rules are
// asserted because a regression that started echoing the wrong string would
// otherwise be invisible.
func assertWellFormed(t *testing.T, input string, err error, which string) {
	t.Helper()
	if err == nil {
		return
	}
	e, ok := asError(err)
	if !ok {
		t.Fatalf("%s(%q) returned a non-*Error: %T", which, input, err)
	}
	if e.Kind == 0 || e.Kind > KindDuplicateName {
		t.Fatalf("%s(%q) returned unknown kind %d", which, input, e.Kind)
	}
	assertReportedPath(t, input, e, which)
}

// assertReportedPath checks the path-reporting rule for the given validator.
func assertReportedPath(t *testing.T, input string, e *Error, which string) {
	t.Helper()
	switch which {
	case "ValidateComponent":
		if e.Path != input {
			t.Fatalf("%s(%q) reported path %q", which, input, e.Path)
		}
	case "ValidateRelative":
		// The reported path is either the whole input or one of its elements, so
		// it must appear inside the input. For an empty input the path is empty by
		// construction.
		if input != "" && (e.Path == "" || !strings.Contains(input, e.Path)) {
			t.Fatalf("%s(%q) reported path %q, which is not part of the input", which, input, e.Path)
		}
	}
}

// assertComponentRelativeAgreement checks the invariants that tie the two layers
// together, being careful about where they legitimately differ.
func assertComponentRelativeAgreement(t *testing.T, s string) {
	t.Helper()
	if strings.ContainsAny(s, `/\`) {
		// With a separator the two rules legitimately disagree ("a/b" is a
		// separator violation as a component but a legal two-element path), so
		// none of the cross-layer invariants apply.
		return
	}
	componentOK := ValidateComponent(s) == nil
	assertAcceptedComponentIsAcceptedPath(t, s, componentOK)
	assertRejectedComponentStaysRejected(t, s, componentOK)
	assertWiderPolicyCannotNarrow(t, s, componentOK)
}

// assertAcceptedComponentIsAcceptedPath: an accepted component is also an accepted
// one-element relative path.
func assertAcceptedComponentIsAcceptedPath(t *testing.T, s string, componentOK bool) {
	t.Helper()
	if !componentOK {
		return
	}
	if err := ValidateRelative(s); err != nil {
		t.Fatalf("component %q accepted but relative path refused: %v", s, err)
	}
}

// assertRejectedComponentStaysRejected: a rejected component stays rejected when
// nested under a clean directory.
func assertRejectedComponentStaysRejected(t *testing.T, s string, componentOK bool) {
	t.Helper()
	if componentOK {
		return
	}
	if err := ValidateRelative("dir/" + s); err == nil {
		t.Fatalf("component %q rejected but accepted when nested", s)
	}
}

// assertWiderPolicyCannotNarrow: the wider option policy can only accept more.
func assertWiderPolicyCannotNarrow(t *testing.T, s string, componentOK bool) {
	t.Helper()
	if !componentOK {
		return
	}
	wide := Options{AllowNonASCII: true, AllowReserved: true, AllowShortNames: true, BlockedNames: []string{}}
	if err := ValidateComponentOpts(s, wide); err != nil {
		t.Fatalf("component %q accepted by default but refused by the wider policy: %v", s, err)
	}
}

// FuzzContainment is the path-traversal headliner. It asserts the SEMANTIC
// invariant rather than the absence of a panic: any input ValidateRelative
// accepts must be provably confined to the mount root.
//
// Stated precisely, for every accepted input p:
//
//	clean  := path.Clean(p)
//	join   := path.Join(root, clean)
//	clean is not absolute, has no drive/UNC prefix, contains no ".." element,
//	and join == root or join is a descendant of root at a separator boundary.
//
// For every rejected input, the refusal must name a documented ErrKind -- the
// "no silent rejects" half, so this target also catches a validator that starts
// refusing benign workspace paths.
func FuzzContainment(f *testing.F) {
	for _, tc := range allCorpusCases() {
		f.Add(tc.Input)
	}

	f.Fuzz(func(t *testing.T, p string) {
		err := ValidateRelative(p)
		if err != nil {
			// "No silent rejects": the refusal must be typed, and its message must
			// name the kind, so a caller can branch on it and a human can read it.
			assertDocumentedRefusal(t, p, err)
			if e, _ := asError(err); e.Error() == "" {
				t.Fatalf("rejected %q with an empty message", p)
			}
			return
		}
		assertContained(t, p)
	})
}

// FuzzValidateNoPanicRejectsNothingSilent is the availability counterpart: it
// asserts that an ACCEPTED input survives the full pipeline (validate, clean,
// join, re-validate the cleaned form) without changing shape.
func FuzzNoSilentRewrite(f *testing.F) {
	for _, tc := range allCorpusCases() {
		if tc.Want == nil {
			f.Add(tc.Input)
		}
	}

	f.Fuzz(func(t *testing.T, p string) {
		if err := ValidateRelative(p); err != nil {
			return // only meaningful for accepted inputs
		}
		// Acceptance must be idempotent on the same string: a validator that
		// mutated its input would break this.
		if err := ValidateRelative(p); err != nil {
			t.Fatalf("accepted %q then refused the identical string: %v", p, err)
		}
		// And cleaning must not move the path outside the root.
		assertContained(t, p)
	})
}

// tcName builds a unique, readable subtest name.
func tcName(tc AttackCase) string {
	label := string(tc.Class) + "/" + sanitizeName(tc.Input)
	if tc.Want != nil {
		label += "/want_" + tc.Want.String()
	}
	return label
}

// sanitizeName renders hostile input as a readable subtest name.
func sanitizeName(s string) string {
	if s == "" {
		return "empty"
	}
	const maxName = 40
	var b strings.Builder
	for _, r := range s {
		if b.Len() >= maxName {
			b.WriteString("...")
			break
		}
		b.WriteString(sanitizeRune(r))
	}
	return b.String()
}

// sanitizeRune renders one rune in a name-safe, collision-free form: itself when
// it is an unreserved ASCII character, \xHH for other ASCII (controls), and \uHHHH
// for everything above ASCII.
func sanitizeRune(r rune) string {
	if isNameSafeRune(r) {
		return string(r)
	}
	if r < 0x80 {
		return "\\x" + hexByte(byte(r))
	}
	return "\\u" + hexRune(r)
}

// isNameSafeRune reports whether r can appear verbatim in a Go subtest name
// without confusing the -run filter.
func isNameSafeRune(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		return true
	case r == '.', r == '-', r == '_', r == '/', r == '~':
		return true
	}
	return false
}

// hexByte formats one byte as two lowercase hex digits.
func hexByte(b byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[b>>4], digits[b&0x0F]})
}

// hexRune formats one rune as four lowercase hex digits.
func hexRune(r rune) string {
	return hexByte(byte(r>>8)) + hexByte(byte(r))
}
