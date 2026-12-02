package securepath

import (
	"sort"
	"strings"
	"testing"
)

func FuzzCaseCollision(f *testing.F) {
	for _, s := range collisionSeeds {
		f.Add(s[0], s[1], s[2])
	}

	f.Fuzz(func(t *testing.T, a, b, c string) {
		names := []string{a, b, c}

		first := CheckSiblings(listingOf(names))
		if again := CheckSiblings(listingOf(names)); !sameVerdict(first, again) {
			t.Fatalf("non-deterministic verdict or message for %q", names)
		}

		wantCollision := referenceHasCollision(names)
		if (first != nil) != wantCollision {
			t.Fatalf("CheckSiblings(%q) collision=%v, reference says %v",
				names, first != nil, wantCollision)
		}

		checkPermutations(t, names, first)
		checkPairs(t, names)
		checkSingletons(t, names)
	})
}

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

func listingOf(order []string) []Sibling {
	out := make([]Sibling, len(order))
	for i, n := range order {
		out[i] = Sibling{Name: n, Key: n}
	}
	return out
}

func sameVerdict(a, b error) bool {
	if (a == nil) != (b == nil) {
		return false
	}
	return a == nil || a.Error() == b.Error()
}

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

func checkSingletons(t *testing.T, names []string) {
	t.Helper()
	for _, n := range names {
		if got := CheckSiblings([]Sibling{{Name: n, Key: n}}); got != nil {
			t.Fatalf("single-element listing %q collided: %v", n, got)
		}
	}
}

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

func containsString(s []string, target string) bool {
	for _, v := range s {
		if v == target {
			return true
		}
	}
	return false
}

func allPermutations(names []string) [][]string {
	out := make([][]string, 0, 6)
	seen := make(map[string]bool, 6)
	for _, p := range [][3]int{{0, 1, 2}, {0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}} {
		perm := []string{names[p[0]], names[p[1]], names[p[2]]}
		key := strings.Join(perm, "\x00")

		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, perm)
	}
	return out
}
