package securepath

import (
	"sort"
	"strings"
	"testing"
)

// FuzzCaseCollision asserts four properties of the sibling-collision registry,
// all of them semantic rather than crash-only:
//
//  1. Determinism: the same listing always yields the same verdict and message.
//  2. Permutation invariance: reordering the listing cannot change either.
//  3. Symmetry: any pair that collides collides in both orders, and a pair
//     collides exactly when its keys are equal.
//  4. Agreement with a reference implementation: the verdict must match the
//     straightforward O(n^2) "does any pair share a key" model, so a bug in the
//     grouping or the sort cannot hide behind properties 1-3 (all three would
//     still hold for a consistently-wrong implementation).
//
// The registry keys on the caller's folded Key, so the reference model folds
// nothing itself: it compares Keys as given, exactly like the implementation.
func FuzzCaseCollision(f *testing.F) {
	for _, s := range collisionSeeds {
		f.Add(s[0], s[1], s[2])
	}

	f.Fuzz(func(t *testing.T, a, b, c string) {
		names := []string{a, b, c}

		// (1) Determinism.
		first := CheckSiblings(listingOf(names))
		if again := CheckSiblings(listingOf(names)); !sameVerdict(first, again) {
			t.Fatalf("non-deterministic verdict or message for %q", names)
		}

		// (4) Agreement with the reference model.
		wantCollision := referenceHasCollision(names)
		if (first != nil) != wantCollision {
			t.Fatalf("CheckSiblings(%q) collision=%v, reference says %v",
				names, first != nil, wantCollision)
		}

		// (2) Permutation invariance and (3) symmetry.
		checkPermutations(t, names, first)
		checkPairs(t, names)
		checkSingletons(t, names)
	})
}

// collisionSeeds are the initial corpus. The NUL-byte rows are the historical
// crasher: the implementation used to pack key+name into one NUL-delimited string
// and mis-split it.
var collisionSeeds = [][3]string{
	{"a.txt", "A.TXT", "b.txt"},
	{"x", "x", "x"},
	{"", "", ""},
	{"Readme.md", "README.md", "readme.md"},
	{"a", "b", "c"},
	{"\x00", "0", "\x00"},
	{"a\x00b", "a\x00b", "c"},
	{"\u00df", "SS", "ss"},
	{"\u00c4", "\u00e4", "a"},
	{"\u6587\u4ef6", "\u6587\u4ef6", "\u6587"},
	{"a", "\u00e1", "A"},
}

// listingOf builds a Sibling slice whose keys are the names themselves. This
// target exercises grouping and ordering, not the caller's fold rule.
func listingOf(order []string) []Sibling {
	out := make([]Sibling, len(order))
	for i, n := range order {
		out[i] = Sibling{Name: n, Key: n}
	}
	return out
}

// sameVerdict reports whether two verdicts agree, including their messages.
func sameVerdict(a, b error) bool {
	if (a == nil) != (b == nil) {
		return false
	}
	return a == nil || a.Error() == b.Error()
}

// checkPermutations requires the verdict and message to be invariant under every
// ordering, and the reported name to be its group's minimum.
func checkPermutations(t *testing.T, names []string, first error) {
	t.Helper()
	wantMsg := ""
	if first != nil {
		wantMsg = first.Error()
	}
	for _, perm := range allPermutations(names) {
		got := CheckSiblings(listingOf(perm))
		if (got != nil) != (first != nil) {
			t.Fatalf("verdict changed under permutation %q -> %q", names, perm)
		}
		if got == nil {
			continue
		}
		if got.Error() != wantMsg {
			t.Fatalf("message changed under permutation %q -> %q:\n  %s\n  %s",
				names, perm, wantMsg, got.Error())
		}
		assertReportedName(t, names, got)
	}
}

// assertReportedName requires the reported path to be present in the listing and
// to be the lexicographic minimum of its colliding group.
func assertReportedName(t *testing.T, names []string, err error) {
	t.Helper()
	e, ok := asError(err)
	if !ok {
		t.Fatalf("not an *Error: %T", err)
	}
	if !containsString(names, e.Path) {
		t.Fatalf("reported name %q is not in the listing %q", e.Path, names)
	}
	if min := referenceSmallestCollidingName(names, e.Path); min != e.Path {
		t.Fatalf("reported %q, want the group minimum %q", e.Path, min)
	}
}

// checkPairs requires symmetry: a pair collides in both orders or neither, and
// collides exactly when the two names are equal.
func checkPairs(t *testing.T, names []string) {
	t.Helper()
	for i := 0; i < len(names); i++ {
		for j := 0; j < len(names); j++ {
			if i == j {
				continue
			}
			assertPairSymmetric(t, names[i], names[j])
		}
	}
}

// assertPairSymmetric checks one ordered pair in both directions.
func assertPairSymmetric(t *testing.T, x, y string) {
	t.Helper()
	fwd := CheckSiblings([]Sibling{{Name: x, Key: x}, {Name: y, Key: y}})
	rev := CheckSiblings([]Sibling{{Name: y, Key: y}, {Name: x, Key: x}})
	if (fwd != nil) != (rev != nil) {
		t.Fatalf("asymmetric verdict for the pair %q/%q", x, y)
	}
	if want := x == y; (fwd != nil) != want {
		t.Fatalf("pair %q/%q collision=%v, want %v (equal keys)", x, y, fwd != nil, want)
	}
}

// checkSingletons requires that a one-element listing never collides.
func checkSingletons(t *testing.T, names []string) {
	t.Helper()
	for _, n := range names {
		if got := CheckSiblings([]Sibling{{Name: n, Key: n}}); got != nil {
			t.Fatalf("single-element listing %q collided: %v", n, got)
		}
	}
}

// referenceHasCollision is the obvious O(n^2) model: any two entries sharing a key
// collide.
func referenceHasCollision(names []string) bool {
	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			if names[i] == names[j] {
				return true
			}
		}
	}
	return false
}

// referenceSmallestCollidingName returns the lexicographic minimum of the group
// that reported belongs to.
func referenceSmallestCollidingName(names []string, reported string) string {
	var group []string
	for _, n := range names {
		if n == reported {
			group = append(group, n)
		}
	}
	if len(group) == 0 {
		return reported
	}
	sort.Strings(group)
	return group[0]
}

// containsString reports whether s contains target.
func containsString(s []string, target string) bool {
	for _, v := range s {
		if v == target {
			return true
		}
	}
	return false
}

// allPermutations returns the distinct orderings of a 3-element slice.
func allPermutations(names []string) [][]string {
	out := make([][]string, 0, 6)
	seen := make(map[string]bool, 6)
	for _, p := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		perm := []string{names[p[0]], names[p[1]], names[p[2]]}
		key := strings.Join(perm, "\x00")
		// Two identical names make some orderings equal; dedupe so the loop
		// does not waste work or report a spurious difference.
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, perm)
	}
	return out
}
