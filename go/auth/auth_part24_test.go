package auth

import (
	"testing"
)

func TestAttenuateNarrows(t *testing.T) {
	user := mustGrant(t, Options{Read: []string{"src/**",
		"spec/*.md"}, Write: []string{"out/**"}, Exec: []string{"go", "git"}, Net: true, MaxBytes: 1024, MaxAtoms: 20})
	cases := []struct {
		name  string
		child Options
	}{{"literal path narrows", Options{Read: []string{"src/main.go"}}},
		{"segment pattern narrows", Options{Read: []string{"src/*.go"}}},
		{"wildcard narrows", Options{Read: []string{"src/*/x"}}},
		{"read only", Options{Read: []string{"src/a/**"}, MaxBytes: 0}},
		{"budget narrows", Options{Write: []string{"out/a.txt"},
			MaxBytes: 10, MaxAtoms: 1}}, {"network off", Options{Net: false,
			MaxBytes: 1}}, {"budget reduced to zero", Options{MaxBytes: 0, MaxAtoms: 0}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { (&reassayLit1224af02Capture{v0: user, v1: tc}).reassayLit1224af02(t) })
	}
	parent := Rights{read: []string{"src/*"}}
	assertAllowed(t, func() error {
		return mustAttenuate(t, parent, Rights{read: []string{"src/a*"}}).Within(parent)
	}(), "src/a* ⊆ src/*")
	parent2 := Rights{read: []string{"src/*.go"}}
	assertAllowed(t, func() error {
		return mustAttenuate(t, parent2, Rights{read: []string{"src/a*.go"}}).Within(parent2)
	}(), "src/a*.go ⊆ src/*.go")
	parent3 := Rights{read: []string{"a/**"}}
	assertAllowed(t, func() error {
		return mustAttenuate(t, parent3, Rights{read: []string{"a/b/**"}}).Within(parent3)
	}(), "a/b/** ⊆ a/**")
}
func TestExecExactNameAndBudget(t *testing.T) {
	r := mustGrant(t, Options{Exec: []string{"git", "go"}, MaxAtoms: 5})
	assertAllowed(t, r.AllowsExec("git"), "exec git")
	assertDenied(t, r.AllowsExec("rm"), "exec rm")
	assertDenied(t, r.AllowsExec("Git"), "exec Git (different case)")
	assertDenied(t, r.AllowsExec("git.exe"), "exec git.exe")
	assertDenied(t, r.AllowsExec("/usr/bin/git"), "exec absolute path")
	assertDenied(t, r.AllowsExec(`C:\bin\git`), "exec Windows path")
	noAtoms := mustAttenuate(t, r, mustGrant(t, Options{Exec: []string{"git"}, MaxAtoms: 0}))
	assertDenied(t, noAtoms.AllowsExec("git"), "exec git with MaxAtoms=0")
}
func TestWriteBudgetZeroDenies(t *testing.T) {
	r := mustAttenuate(t, mustGrant(t, Options{Write: []string{"**"},
		MaxBytes: 10}), mustGrant(t, Options{Write: []string{"**"}, MaxBytes: 0}))
	assertDenied(t, r.AllowsWrite("a.txt"), "write a.txt with MaxBytes=0 (0 means no write)")
	positive := mustAttenuate(t, mustGrant(t, Options{Write: []string{"**"},
		MaxBytes: 10}), mustGrant(t, Options{Write: []string{"**"}, MaxBytes: 1}))
	assertAllowed(t, positive.AllowsWrite("a.txt"), "write a.txt with MaxBytes=1")
}
func TestInvalidPatternRejected(t *testing.T) {
	for _, pattern := range []string{"", "/a", "a/", "a//b", "a/../b", `a\b`, "a:b"} {
		t.Run(pattern, func(t *testing.T) {
			if _, err := Grant(Options{Read: []string{pattern}}); err == nil {
				t.Fatalf("invalid read pattern %q should be rejected", pattern)
			}
			if _, err := Grant(Options{Write: []string{pattern}}); err == nil {
				t.Fatalf("invalid write pattern %q should be rejected", pattern)
			}
		})
	}
}
func TestInvalidExecNameRejected(t *testing.T) {
	for _, program := range []string{"", ".", "..", "a/b", `a\b`, "C:/git", "git\x00"} {
		t.Run(program, func(t *testing.T) {
			if _, err := Grant(Options{Exec: []string{program}}); err == nil {
				t.Fatalf("invalid program name %q should be rejected", program)
			}
		})
	}
}
