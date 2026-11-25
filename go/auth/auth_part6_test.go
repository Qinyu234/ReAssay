package auth

import "testing"

type _ra60897dcbCtx struct {
	v0 *testing.T
	v1 Rights
	v2 []Rights
	v3 int
	v4 Rights
	v5 error
	v6 []struct {
		name  string
		right Rights
	}
	v7 struct {
		name  string
		right Rights
	}
	defers []func()
	t9     []Rights
	t10    []struct {
		name  string
		right Rights
	}
}

func (__ractx *_ra60897dcbCtx) _ra60897dcbStep1() {
	__ractx.v1 = Rights{}
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbStep2() {
	__ractx.v2 = []Rights{{}, {read: []string{"**"}},
		{write: []string{"**"}, maxBytes: 1}, {exec: []string{"git"},
			maxAtoms: 1}, {net: true}, {maxBytes: -1, maxAtoms: -1},
		{read: []string{"a/**"}, write: []string{"b/**"}, exec: []string{"go"}, net: true, maxBytes: 9, maxAtoms: 2}}
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbRangeValue4() {
	__ractx.t9 = __ractx.v2
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbCond7() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbIfInit8() {
	__ractx.v5 = __ractx.v1.Within(__ractx.v4)
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbStep10() {
	__ractx.v0.Fatalf("parent[%d]: empty Rights must be ⊆ any Rights, got: %v", __ractx.v3, __ractx.v5)
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbThen9() {
	__ractx._ra60897dcbStep10()
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbIf6() {
	__ractx._ra60897dcbIfInit8()
	if __ractx._ra60897dcbCond7() {
		__ractx._ra60897dcbThen9()
	}
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbLoop5() {
	__ractx._ra60897dcbIf6()
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbRange3() {
	__ractx._ra60897dcbRangeValue4()
	for __ractx.v3, __ractx.v4 = range __ractx.t9 {
		if _ra60897dcbRunLoop(1, func() {
			__ractx._ra60897dcbLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbStep11() {
	__ractx.v6 = []struct {
		name  string
		right Rights
	}{{"one extra read", Rights{read: []string{"a"}}},
		{"one extra write", Rights{write: []string{"a"}}},
		{"one extra exec", Rights{exec: []string{"git"}}}, {"network true",
			Rights{net: true}}, {"write budget present", Rights{maxBytes: 1}},
		{"atom budget present", Rights{maxAtoms: 1}}, {"write budget unlimited",
			Rights{maxBytes: -1}}, {"atom budget unlimited",
			Rights{maxAtoms: -1}}, {"invalid negative budget",
			Rights{maxBytes: -2}}, {"invalid negative atom budget", Rights{maxAtoms: -2}}}
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbRangeValue13() {
	__ractx.t10 = __ractx.v6
}
