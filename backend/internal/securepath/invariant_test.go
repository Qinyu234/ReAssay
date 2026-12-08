package securepath

import (
	"path"
	"path/filepath"
	"strings"
	"testing"
)

const rootSentinel = "/mnt/workspace"

type ContainmentVerdict struct {
	Cleaned string

	Joined string

	Inside bool
}

func CheckContainment(rel string) ContainmentVerdict {
	cleaned := path.Clean(rel)
	joined := path.Join(rootSentinel, cleaned)

	v := ContainmentVerdict{Cleaned: cleaned, Joined: joined}
	inside := joined == rootSentinel || strings.HasPrefix(joined, rootSentinel+"/")
	v.Inside = inside && !hasParentElement(cleaned) && !isAbsoluteShape(cleaned)
	return v
}

func hasParentElement(p string) bool {
	normalised := strings.ReplaceAll(p, `\`, "/")
	for _, part := range strings.Split(normalised, "/") {
		if part == ".." {
			return true
		}
	}
	return false
}

func isAbsoluteShape(p string) bool {
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, `\`) {
		return true
	}
	if strings.HasPrefix(p, "//") || strings.HasPrefix(p, `\\`) {
		return true
	}
	return len(p) >= 2 && p[1] == ':' && isASCIILetter(p[0])
}

func assertContained(t *testing.T, rel string) {
	t.Helper()
	v := CheckContainment(rel)
	if v.Inside {
		return
	}
	t.Fatalf("accepted path escapes the root: %q -> clean %q -> join %q", rel, v.Cleaned, v.Joined)
}

func allCorpusCases() []AttackCase {
	cases := make([]AttackCase, 0, len(attackCorpus)+8)
	cases = append(cases, attackCorpus...)
	cases = append(cases, LengthClassCases()...)
	return cases
}

func TestAttackCorpus(t *testing.T) {
	for _, tc := range allCorpusCases() {
		t.Run(tcName(tc), func(t *testing.T) { assertCorpusVerdict(t, tc) })
	}
}

func assertCorpusVerdict(t *testing.T, tc AttackCase) {
	t.Helper()
	err := ValidateRelative(tc.Input)

	if tc.Want == nil {
		if err != nil {
			t.Fatalf("ValidateRelative(%q) = %v, want accepted", tc.Input, err)
		}

		assertContained(t, tc.Input)
		return
	}

	if err == nil {
		t.Fatalf("ValidateRelative(%q) = nil, want %s", tc.Input, *tc.Want)
	}
	if !IsKind(err, *tc.Want) {
		t.Fatalf("ValidateRelative(%q) = %v, want kind %s", tc.Input, err, *tc.Want)
	}

	assertDocumentedRefusal(t, tc.Input, err)
}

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

func TestNoValidPathIsSilentlyRejected(t *testing.T) {
	benign := []string{
		"README.md",
		"go.mod",
		"backend/internal/hlc/hlc.go",
		"app/src/components/Todo.tsx",
		"docs/engineering/style.md",
		"dir/sub-dir/file_name.ext",
		"\u540d\u524d/\u30d5\u30a1\u30a4\u30eb.txt",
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

func TestDifferentialAgainstFilepathClean(t *testing.T) {
	for _, tc := range allCorpusCases() {
		assertCleanAgreement(t, tc.Input)
	}
}

func assertCleanAgreement(t *testing.T, input string) {
	t.Helper()
	cleaned := filepath.Clean(input)
	cleanedIsSafe := !filepath.IsAbs(cleaned) && !hasParentElement(cleaned)
	err := ValidateRelative(input)
	weAccept := err == nil

	if weAccept && !cleanedIsSafe {
		t.Fatalf("DANGEROUS DIVERGENCE: we accept %q but filepath.Clean gives %q", input, cleaned)
	}

	if !weAccept && cleanedIsSafe {
		assertDocumentedRefusal(t, input, err)
	}
}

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

func TestDifferentialDivergencesAreDocumented(t *testing.T) {

	stricter := []string{"a/b/", "dir/foo./bar", "foo. ", "foo ."}
	for _, in := range stricter {
		if err := ValidateRelative(in); err == nil {
			t.Fatalf("%q should be refused (documented divergence from filepath.Clean)", in)
		}
	}
}

func FuzzValidateNoPanic(f *testing.F) {
	for _, tc := range allCorpusCases() {
		f.Add(tc.Input)
	}

	f.Fuzz(func(t *testing.T, s string) {
		assertNoPanicDeterministic(t, s)
		assertComponentRelativeAgreement(t, s)
	})
}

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

func assertReportedPath(t *testing.T, input string, e *Error, which string) {
	t.Helper()
	switch which {
	case "ValidateComponent":
		if e.Path != input {
			t.Fatalf("%s(%q) reported path %q", which, input, e.Path)
		}
	case "ValidateRelative":

		if input != "" && (e.Path == "" || !strings.Contains(input, e.Path)) {
			t.Fatalf("%s(%q) reported path %q, which is not part of the input", which, input, e.Path)
		}
	}
}

func assertComponentRelativeAgreement(t *testing.T, s string) {
	t.Helper()
	if strings.ContainsAny(s, `/\`) {

		return
	}
	componentOK := ValidateComponent(s) == nil
	assertAcceptedComponentIsAcceptedPath(t, s, componentOK)
	assertRejectedComponentStaysRejected(t, s, componentOK)
	assertWiderPolicyCannotNarrow(t, s, componentOK)
}

func assertAcceptedComponentIsAcceptedPath(t *testing.T, s string, componentOK bool) {
	t.Helper()
	if !componentOK {
		return
	}
	if err := ValidateRelative(s); err != nil {
		t.Fatalf("component %q accepted but relative path refused: %v", s, err)
	}
}

func assertRejectedComponentStaysRejected(t *testing.T, s string, componentOK bool) {
	t.Helper()
	if componentOK {
		return
	}
	if err := ValidateRelative("dir/" + s); err == nil {
		t.Fatalf("component %q rejected but accepted when nested", s)
	}
}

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

func FuzzContainment(f *testing.F) {
	for _, tc := range allCorpusCases() {
		f.Add(tc.Input)
	}

	f.Fuzz(func(t *testing.T, p string) {
		err := ValidateRelative(p)
		if err != nil {

			assertDocumentedRefusal(t, p, err)
			if e, _ := asError(err); e.Error() == "" {
				t.Fatalf("rejected %q with an empty message", p)
			}
			return
		}
		assertContained(t, p)
	})
}

func FuzzNoSilentRewrite(f *testing.F) {
	for _, tc := range allCorpusCases() {
		if tc.Want == nil {
			f.Add(tc.Input)
		}
	}

	f.Fuzz(func(t *testing.T, p string) {
		if err := ValidateRelative(p); err != nil {
			return
		}

		if err := ValidateRelative(p); err != nil {
			t.Fatalf("accepted %q then refused the identical string: %v", p, err)
		}

		assertContained(t, p)
	})
}

func tcName(tc AttackCase) string {
	label := string(tc.Class) + "/" + sanitizeName(tc.Input)
	if tc.Want != nil {
		label += "/want_" + tc.Want.String()
	}
	return label
}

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

func sanitizeRune(r rune) string {
	if isNameSafeRune(r) {
		return string(r)
	}
	if r < 0x80 {
		return "\\x" + hexByte(byte(r))
	}
	return "\\u" + hexRune(r)
}

func isNameSafeRune(r rune) bool {
	switch {
	case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
		return true
	case r == '.', r == '-', r == '_', r == '/', r == '~':
		return true
	}
	return false
}

func hexByte(b byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[b>>4], digits[b&0x0F]})
}

func hexRune(r rune) string {
	return hexByte(byte(r>>8)) + hexByte(byte(r))
}
