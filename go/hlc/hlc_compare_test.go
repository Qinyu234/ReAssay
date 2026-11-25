package hlc

import (
	"sort"
	"testing"
)

func TestCompareTotalOrder(t *testing.T) {
	stamps := []Stamp{
		{Wall: 0, Counter: 0, Node: ""},
		{Wall: 0, Counter: 0, Node: "a"},
		{Wall: 0, Counter: 0, Node: "b"},
		{Wall: 0, Counter: 1, Node: "a"},
		{Wall: 1, Counter: 0, Node: "a"},
		{Wall: 1, Counter: 0, Node: "b"},
		{Wall: 1, Counter: 7, Node: "a"},
		{Wall: 9, Counter: 0, Node: "a"},
		{Wall: -1, Counter: 99, Node: "z"},
	}

	for i := range stamps {
		for j := range stamps {
			a, b := stamps[i], stamps[j]
			if got, want := Compare(a, b), -Compare(b, a); got != want {
				t.Fatalf("antisymmetry failed: Compare(%v,%v)=%d, -Compare(%v,%v)=%d", a, b, got, b, a, want)
			}
			if i == j && Compare(a, b) != 0 {
				t.Fatalf("Compare(%v,%v) should be 0, actual %d", a, b, Compare(a, b))
			}
		}
	}

	for i := range stamps {
		for j := range stamps {
			for k := range stamps {
				a, b, c := stamps[i], stamps[j], stamps[k]
				if Compare(a, b) < 0 && Compare(b, c) < 0 && Compare(a, c) >= 0 {
					t.Fatalf("transitivity failed: %v < %v < %v, but Compare(a,c)=%d", a, b, c, Compare(a, c))
				}
			}
		}
	}

	a := Stamp{Wall: 1, Counter: 1, Node: "alpha"}
	b := Stamp{Wall: 1, Counter: 1, Node: "beta"}
	if Compare(a, b) >= 0 || Compare(b, a) <= 0 {
		t.Fatalf("same (Wall,Counter) should sort by Node: Compare(alpha,beta)=%d", Compare(a, b))
	}
	if a.String() >= b.String() {
		t.Fatalf("Node string order should agree as well: %q >= %q", a.String(), b.String())
	}

	sorted := append([]Stamp(nil), stamps...)
	sort.Slice(sorted, func(i, j int) bool { return Compare(sorted[i], sorted[j]) < 0 })
	for i := 1; i < len(sorted); i++ {
		if Compare(sorted[i-1], sorted[i]) >= 0 {
			t.Fatalf("after sorting, item %d/%d is not strictly increasing: %v >= %v", i-1, i, sorted[i-1], sorted[i])
		}
	}
}
