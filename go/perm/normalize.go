package perm

import "fmt"

func knownKind(kind Kind) bool {
	switch kind {
	case KindRead, KindWrite, KindExecute, KindConfigure, KindDelegate:
		return true
	default:
		return false
	}
}
func normalizeKinds(kinds []Kind, delegate bool) (result1 []Kind, result2 bool, result3 error) {
	__ractx := &_ra1491b6b0Ctx{v0: kinds, v1: delegate}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra1491b6b0RecoverReturn(value)
	}()
	defer func() {
		_ra1491b6b0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra1491b6b0Ctx struct {
	v0     []Kind
	v1     bool
	t2     []Kind
	t3     bool
	t4     error
	v5     map[Kind]bool
	v6     []Kind
	v7     Kind
	defers []func()
	t9     []Kind
}

func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Step1() {
	__ractx.v5 = make(map[Kind]bool, len(__ractx.v0)+1)
	__ractx.v6 = make([]Kind, 0, len(__ractx.v0)+1)
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0RangeValue3() {
	__ractx.t9 = __ractx.v0
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Cond6() bool {
	return !knownKind(__ractx.v7)
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Then7() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, false, fmt.Errorf("invalid grant: unknown permission kind %q", __ractx.v7)
		panic(_ra1491b6b0Return)
	}
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0If5() {
	if __ractx._ra1491b6b0Cond6() {
		__ractx._ra1491b6b0Then7()
	}
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Cond9() bool {
	return __ractx.v7 == KindDelegate && !__ractx.v1
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Then10() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, false,
			fmt.Errorf("invalid grant: requesting the delegate kind requires Delegate to be set")
		panic(_ra1491b6b0Return)
	}
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0If8() {
	if __ractx._ra1491b6b0Cond9() {
		__ractx._ra1491b6b0Then10()
	}
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Cond12() bool {
	return !__ractx.v5[__ractx.v7]
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Step14() {
	__ractx.v5[__ractx.v7] = true
	__ractx.v6 = append(__ractx.v6, __ractx.v7)
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Then13() {
	__ractx._ra1491b6b0Step14()
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0If11() {
	if __ractx._ra1491b6b0Cond12() {
		__ractx._ra1491b6b0Then13()
	}
}
func (__ractx *_ra1491b6b0Ctx) _ra1491b6b0Loop4() {
	__ractx._ra1491b6b0If5()
	__ractx._ra1491b6b0If8()
	__ractx._ra1491b6b0If11()
}
