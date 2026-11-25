package executor

import "testing"

func _rad2f00a33All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad2f00a33Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestResolveMountRejectsInvalidNames(t *testing.T) {
	cases := []struct {
		name    string
		owner   string
		project string
	}{{name: "owner dot", owner: ".", project: "proj"},
		{name: "owner dot-dot", owner: "..", project: "proj"},
		{name: "owner slash", owner: "a/b", project: "proj"},
		{name: "owner space", owner: "a b", project: "proj"},
		{name: "project colon", owner: "alice", project: "a:b"}, {name: "project empty", owner: "alice", project: ".."}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := resolveMount(tc.owner, tc.project, t.TempDir()); err == nil {
				t.Fatalf("invalid mount %q/%q was not rejected", tc.owner, tc.project)
			}
		})
	}
}
func TestValidMountName(t *testing.T) {
	__ractx := &_ra635d160cCtx{v0: t}
	defer func() {
		value := recover()
		_ra635d160cRecoverReturn(value)
	}()
	defer func() {
		_ra635d160cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra635d160cCtx struct {
	v0     *testing.T
	v1     string
	v2     string
	defers []func()
	t4     []string
	t5     []string
}

func (__ractx *_ra635d160cCtx) _ra635d160cRangeValue2() {
	__ractx.t4 = []string{"alice", "a-b_c", "A1"}
}
func (__ractx *_ra635d160cCtx) _ra635d160cCond5() bool {
	return !validMountName(__ractx.v1)
}
func (__ractx *_ra635d160cCtx) _ra635d160cStep7() {
	__ractx.v0.Fatalf("%q should be valid", __ractx.v1)
}
func (__ractx *_ra635d160cCtx) _ra635d160cThen6() {
	__ractx._ra635d160cStep7()
}
func (__ractx *_ra635d160cCtx) _ra635d160cIf4() {
	if __ractx._ra635d160cCond5() {
		__ractx._ra635d160cThen6()
	}
}
func (__ractx *_ra635d160cCtx) _ra635d160cLoop3() {
	__ractx._ra635d160cIf4()
}
func (__ractx *_ra635d160cCtx) _ra635d160cRange1() {
	__ractx._ra635d160cRangeValue2()
	for _, __ractx.v1 = range __ractx.t4 {
		if _ra635d160cRunLoop(1, func() {
			__ractx._ra635d160cLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra635d160cCtx) _ra635d160cRangeValue9() {
	__ractx.t5 = []string{"", ".", "..", "a/b", "a b", "a.b", "café"}
}
func (__ractx *_ra635d160cCtx) _ra635d160cCond12() bool {
	return validMountName(__ractx.v2)
}
