package reversibility

import "testing"

func TestClassString(t *testing.T) {
	cases := []struct {
		class Class
		want  string
	}{
		{Reversible, "reversible"},
		{Conditional, "conditional"},
		{Irreversible, "irreversible"},
		{Class(99), "unknown"},
	}
	for _, tc := range cases {
		if got := tc.class.String(); got != tc.want {
			t.Fatalf("Class(%d).String() = %q, want %q", int(tc.class), got, tc.want)
		}
	}
}
