package auth

import (
	"testing"
)

func TestA6ConservativeMatching(t *testing.T) {
	t.Run("src/** rejects parent traversal", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertDenied(t, r.AllowsWrite("src/../../etc/passwd"), "src/** write src/../../etc/passwd")
		assertDenied(t, r.AllowsWrite("src/../etc/passwd"), "src/** write src/../etc/passwd")
	})
	t.Run("src/** rejects the directory itself", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertDenied(t, r.AllowsWrite("src"), "src/** write src")
		assertDenied(t, r.AllowsWrite("src/"), "src/** writes src/ (trailing slash)")
	})
	t.Run("src/** rejects same-prefix siblings", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertDenied(t, r.AllowsWrite("srcx/a"), "src/** write srcx/a")
	})
	t.Run("src/** allows real descendants", func(t *testing.T) {
		r := writeSet(t, "src/**")
		assertAllowed(t, r.AllowsWrite("src/a/b.txt"), "src/** write src/a/b.txt")
		assertAllowed(t, r.AllowsWrite("src/a"), "src/** write src/a")
	})
	t.Run("*.txt allows the root directory only", func(t *testing.T) {
		r := writeSet(t, "*.txt")
		assertAllowed(t, r.AllowsWrite("a.txt"), "*.txt write a.txt")
		assertAllowed(t, r.AllowsWrite("notes.txt"), "*.txt write notes.txt")
		assertDenied(t, r.AllowsWrite("dir/a.txt"), "*.txt write dir/a.txt")
		assertDenied(t, r.AllowsWrite("a.txtx"), "*.txt write a.txtx")
		assertDenied(t, r.AllowsWrite("a"), "*.txt write a")
	})
	t.Run("read patterns are equally conservative", func(t *testing.T) {
		r := readSet(t, "src/**")
		assertAllowed(t, r.AllowsRead("src/main.go"), "src/** read src/main.go")
		assertDenied(t, r.AllowsRead("src"), "src/** read src")
		assertDenied(t, r.AllowsRead("srcx/main.go"), "src/** read srcx/main.go")
		assertDenied(t, r.AllowsRead("src/../secret"), "src/** read src/../secret")
	})
	t.Run("double star only matches a whole segment", func(t *testing.T) {
		r := readSet(t, "a/**/x")
		assertAllowed(t, r.AllowsRead("a/b/x"), "a/**/x read a/b/x")
		assertAllowed(t, r.AllowsRead("a/b/c/x"), "a/**/x read a/b/c/x")
		assertDenied(t, r.AllowsRead("a/x"), "a/**/x reads a/x (** requires at least one segment)")
		assertAllowed(t, readSet(t, "a/*b*/x").AllowsRead("a/xb/x"), "an in-segment ** is equivalent to *")
	})
}
func TestUnlimitedBudgetWithinFiniteParent(t *testing.T) {
	parent := mustGrant(t, Options{Read: []string{"**"}, MaxBytes: 100, MaxAtoms: 10})
	cases := []struct {
		name  string
		child Options
	}{{"write budget unlimited", Options{Read: []string{"**"},
		MaxBytes: -1, MaxAtoms: 10}}, {"atom budget unlimited", Options{Read: []string{"**"}, MaxBytes: 100, MaxAtoms: -1}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) { (&reassayLitd070e847Capture{v0: parent, v1: tc}).reassayLitd070e847(t) })
	}
}
func TestFiniteBudgetWithinUnlimitedParent(t *testing.T) {
	__ractx := &_ra43805573Ctx{v0: t}
	defer func() {
		value := recover()
		_ra43805573RecoverReturn(value)
	}()
	defer func() {
		_ra43805573RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra43805573Ctx struct {
	v0     *testing.T
	v1     Rights
	v2     Options
	v3     Rights
	v4     error
	v5     Rights
	defers []func()
	t7     []Options
}

func (__ractx *_ra43805573Ctx) _ra43805573Step1() {
	__ractx.v1 = mustGrant(__ractx.v0, Options{Read: []string{"**"}, MaxBytes: -1, MaxAtoms: -1})
}
func (__ractx *_ra43805573Ctx) _ra43805573RangeValue3() {
	__ractx.t7 = []Options{{Read: []string{"**"}, MaxBytes: 100,
		MaxAtoms: 10}, {Read: []string{"**"}}, {Read: []string{"**"}, MaxBytes: -1, MaxAtoms: -1}}
}
func (__ractx *_ra43805573Ctx) _ra43805573Step5() {
	__ractx.v3 = mustGrant(__ractx.v0, __ractx.v2)
}
