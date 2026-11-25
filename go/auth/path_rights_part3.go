package auth

import "fmt"

type _ra403d870aCtx struct {
	v0     Rights
	v1     string
	t2     error
	v3     []string
	v4     error
	v5     string
	v6     []string
	v7     bool
	defers []func()
	t9     []string
}

func (__ractx *_ra403d870aCtx) _ra403d870aCond2() bool {
	return len(__ractx.v0.write) == 0
}
func (__ractx *_ra403d870aCtx) _ra403d870aThen3() {
	{
		__ractx.t2 = fmt.Errorf("write denied for %q: this session has no write rights", __ractx.v1)
		panic(_ra403d870aReturn)
	}
}
func (__ractx *_ra403d870aCtx) _ra403d870aIf1() {
	if __ractx._ra403d870aCond2() {
		__ractx._ra403d870aThen3()
	}
}
func (__ractx *_ra403d870aCtx) _ra403d870aCond5() bool {
	return __ractx.v0.maxBytes == 0
}
func (__ractx *_ra403d870aCtx) _ra403d870aThen6() {
	{
		__ractx.t2 = fmt.Errorf("write denied for %q: this session's write budget is 0 (0 means no writes)", __ractx.v1)
		panic(_ra403d870aReturn)
	}
}
func (__ractx *_ra403d870aCtx) _ra403d870aIf4() {
	if __ractx._ra403d870aCond5() {
		__ractx._ra403d870aThen6()
	}
}
func (__ractx *_ra403d870aCtx) _ra403d870aCond8() bool {
	return __ractx.v0.maxBytes < unlimitedBudget
}
func (__ractx *_ra403d870aCtx) _ra403d870aThen9() {
	{
		__ractx.t2 = fmt.Errorf("write denied for %q: this session's write budget %d is invalid",
			__ractx.v1, __ractx.v0.maxBytes)
		panic(_ra403d870aReturn)
	}
}
func (__ractx *_ra403d870aCtx) _ra403d870aIf7() {
	if __ractx._ra403d870aCond8() {
		__ractx._ra403d870aThen9()
	}
}
func (__ractx *_ra403d870aCtx) _ra403d870aStep10() {
	__ractx.v3, __ractx.v4 = parsePath(__ractx.v1)
}
func (__ractx *_ra403d870aCtx) _ra403d870aCond12() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra403d870aCtx) _ra403d870aThen13() {
	{
		__ractx.t2 = fmt.Errorf("write denied for %q: %v", __ractx.v1, __ractx.v4)
		panic(_ra403d870aReturn)
	}
}
func (__ractx *_ra403d870aCtx) _ra403d870aIf11() {
	if __ractx._ra403d870aCond12() {
		__ractx._ra403d870aThen13()
	}
}
func (__ractx *_ra403d870aCtx) _ra403d870aRangeValue15() {
	__ractx.t9 = __ractx.v0.write
}
func (__ractx *_ra403d870aCtx) _ra403d870aStep17() {
	__ractx.v6, __ractx.v7 = parsePattern(__ractx.v5)
}
func (__ractx *_ra403d870aCtx) _ra403d870aCond19() bool {
	return !__ractx.v7
}
func (__ractx *_ra403d870aCtx) _ra403d870aThen20() {
	panic(_ra403d870aLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra403d870aCtx) _ra403d870aIf18() {
	if __ractx._ra403d870aCond19() {
		__ractx._ra403d870aThen20()
	}
}
