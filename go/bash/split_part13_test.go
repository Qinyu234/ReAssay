package bash

import "testing"

func TestUnbalancedAndTrailingBackslashAreRejected(t *testing.T) {
	__ractx := &_rada4f655aCtx{v0: t}
	defer func() {
		value := recover()
		_rada4f655aRecoverReturn(value)
	}()
	defer func() {
		_rada4f655aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rada4f655aCtx struct {
	v0     *testing.T
	v1     map[string]string
	v2     string
	v3     string
	v4     error
	defers []func()
	t6     map[string]string
}

func (__ractx *_rada4f655aCtx) _rada4f655aStep1() {
	__ractx.v1 = map[string]string{`echo "abc`: "unbalanced double quote",
		`echo 'abc`: "unbalanced single quote", `cp a\`: "trailing backslash", `echo "abc\`: "trailing backslash"}
}
func (__ractx *_rada4f655aCtx) _rada4f655aRangeValue3() {
	__ractx.t6 = __ractx.v1
}
func (__ractx *_rada4f655aCtx) _rada4f655aStep5() {
	_, __ractx.v4 = Split(__ractx.v2)
}
func (__ractx *_rada4f655aCtx) _rada4f655aCond7() bool {
	return __ractx.v4 == nil
}
func (__ractx *_rada4f655aCtx) _rada4f655aStep9() {
	__ractx.v0.Errorf("accepted malformed line: %q", __ractx.v2)
}
func (__ractx *_rada4f655aCtx) _rada4f655aThen8() {
	__ractx._rada4f655aStep9()
	panic(_rada4f655aLoop{id: 1, breakLoop: false})
}
func (__ractx *_rada4f655aCtx) _rada4f655aIf6() {
	if __ractx._rada4f655aCond7() {
		__ractx._rada4f655aThen8()
	}
}
func (__ractx *_rada4f655aCtx) _rada4f655aCond11() bool {
	return __ractx.v4.Error() != __ractx.v3
}
func (__ractx *_rada4f655aCtx) _rada4f655aStep13() {
	__ractx.v0.Errorf("Split(%q) error = %q, want %q", __ractx.v2, __ractx.v4, __ractx.v3)
}
func (__ractx *_rada4f655aCtx) _rada4f655aThen12() {
	__ractx._rada4f655aStep13()
}
func (__ractx *_rada4f655aCtx) _rada4f655aIf10() {
	if __ractx._rada4f655aCond11() {
		__ractx._rada4f655aThen12()
	}
}
func (__ractx *_rada4f655aCtx) _rada4f655aLoop4() {
	__ractx._rada4f655aStep5()
	__ractx._rada4f655aIf6()
	__ractx._rada4f655aIf10()
}
func (__ractx *_rada4f655aCtx) _rada4f655aRange2() {
	__ractx._rada4f655aRangeValue3()
	for __ractx.v2, __ractx.v3 = range __ractx.t6 {
		if _rada4f655aRunLoop(1, func() {
			__ractx._rada4f655aLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_rada4f655aCtx) execute() {
	__ractx._rada4f655aStep1()
	__ractx._rada4f655aRange2()
}

var _rada4f655aReturn = &struct{}{}

type _rada4f655aLoop struct {
	id        int
	breakLoop bool
}
