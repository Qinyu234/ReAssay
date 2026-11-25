package auth

import "fmt"

func (r Rights) Within(parent Rights) (result1 error) {
	__ractx := &_ra2519075aCtx{v0: r, v1: parent}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra2519075aRecoverReturn(value)
	}()
	defer func() {
		_ra2519075aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2519075aCtx struct {
	v0     Rights
	v1     Rights
	t2     error
	v3     error
	v4     error
	v5     error
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_ra2519075aCtx) _ra2519075aCond2() bool {
	return __ractx.v0.equal(__ractx.v1)
}
func (__ractx *_ra2519075aCtx) _ra2519075aThen3() {
	{
		__ractx.t2 = nil
		panic(_ra2519075aReturn)
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aIf1() {
	if __ractx._ra2519075aCond2() {
		__ractx._ra2519075aThen3()
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aCond5() bool {
	return __ractx.v0.maxBytes < unlimitedBudget || __ractx.v0.maxAtoms < unlimitedBudget
}
func (__ractx *_ra2519075aCtx) _ra2519075aThen6() {
	{
		__ractx.t2 = fmt.Errorf("invalid rights: budget must be -1 (no limit), 0, or a positi"+
			"ve number (MaxBytes=%d, MaxAtoms=%d)", __ractx.v0.maxBytes, __ractx.v0.maxAtoms)
		panic(_ra2519075aReturn)
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aIf4() {
	if __ractx._ra2519075aCond5() {
		__ractx._ra2519075aThen6()
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aCond8() bool {
	return __ractx.v1.maxBytes < unlimitedBudget || __ractx.v1.maxAtoms < unlimitedBudget
}
func (__ractx *_ra2519075aCtx) _ra2519075aThen9() {
	{
		__ractx.t2 = fmt.Errorf("invalid parent rights: budget must be -1 (no limit), 0, or a"+
			" positive number (MaxBytes=%d, MaxAtoms=%d)", __ractx.v1.maxBytes, __ractx.v1.maxAtoms)
		panic(_ra2519075aReturn)
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aIf7() {
	if __ractx._ra2519075aCond8() {
		__ractx._ra2519075aThen9()
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aCond11() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2519075aCtx) _ra2519075aIfInit12() {
	__ractx.v3 = pathsWithin(__ractx.v0.read, __ractx.v1.read, "read")
}
func (__ractx *_ra2519075aCtx) _ra2519075aThen13() {
	{
		__ractx.t2 = __ractx.v3
		panic(_ra2519075aReturn)
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aIf10() {
	__ractx._ra2519075aIfInit12()
	if __ractx._ra2519075aCond11() {
		__ractx._ra2519075aThen13()
	}
}
func (__ractx *_ra2519075aCtx) _ra2519075aCond15() bool {
	return __ractx.v4 != nil
}
