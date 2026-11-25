package auth

import (
	"fmt"
	"testing"
)

func mustGrant(t *testing.T, opts Options) Rights {
	t.Helper()
	got, err := Grant(opts)
	if err != nil {
		t.Fatalf("Grant(%+v) failed unexpectedly: %v", opts, err)
	}
	return got
}
func mustAttenuate(t *testing.T, parent, child Rights) Rights {
	t.Helper()
	got, err := Attenuate(parent, child)
	if err != nil {
		t.Fatalf("Attenuate failed unexpectedly: %v", err)
	}
	return got
}
func writeSet(t *testing.T, patterns ...string) Rights {
	t.Helper()
	return mustAttenuate(t, Rights{write: []string{"**"}, maxBytes: 1 << 20}, Rights{write: patterns, maxBytes: 1 << 20})
}
func readSet(t *testing.T, patterns ...string) Rights {
	t.Helper()
	return mustAttenuate(t, Rights{read: []string{"**"}}, Rights{read: patterns})
}
func assertDenied(t *testing.T, err error, what string, args ...any) {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected a denial, but it was allowed", fmt.Sprintf(what, args...))
	}
}
func assertAllowed(t *testing.T, err error, what string, args ...any) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: expected to be allowed, but was denied: %v", fmt.Sprintf(what, args...), err)
	}
}
func TestA1SelfWithin(t *testing.T) {
	cases := []struct {
		name  string
		right Rights
	}{{"zero value", Rights{}}, {"read only", Rights{read: []string{"src/**"}}},
		{"write and budget only", Rights{write: []string{"*.txt"},
			maxBytes: 10}}, {"exec and budget only", Rights{exec: []string{"git"},
			maxAtoms: 1}}, {"network only", Rights{net: true}},
		{"unlimited budget", Rights{maxBytes: -1, maxAtoms: -1}},
		{"all fields from Grant", mustGrant(t, Options{Read: []string{"src/*.go",
			"spec/**"}, Write: []string{"out/**"}, Exec: []string{"go",
			"git"}, Net: true, MaxBytes: 100, MaxAtoms: 5})}, {"malformed pattern literal", Rights{read: []string{"../etc"}}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.right.Within(tc.right); err != nil {
				t.Fatalf("r.Within(r) must be nil, got: %v", err)
			}
		})
	}
}
func TestA2Transitive(t *testing.T) {
	__ractx := &_ra19bd1c99Ctx{v0: t}
	defer func() {
		value := recover()
		_ra19bd1c99RecoverReturn(value)
	}()
	defer func() {
		_ra19bd1c99RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
