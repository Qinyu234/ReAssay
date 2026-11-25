package perm

import "fmt"

func Attenuate(parent, child Capability) (result1 Capability, result2 error) {
	__ractx := &_ra92f18712Ctx{v0: parent, v1: child}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra92f18712RecoverReturn(value)
	}()
	defer func() {
		_ra92f18712RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra92f18712Ctx struct {
	v0     Capability
	v1     Capability
	t2     Capability
	t3     error
	v4     Kind
	v5     error
	v6     error
	defers []func()
	t8     []Kind
}

func (__ractx *_ra92f18712Ctx) _ra92f18712RangeValue2() {
	__ractx.t8 = __ractx.v1.kinds
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Cond5() bool {
	return !knownKind(__ractx.v4)
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Then6() {
	{
		__ractx.t2, __ractx.t3 = Capability{}, fmt.Errorf("invalid permission: unknown permission kind %q", __ractx.v4)
		panic(_ra92f18712Return)
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712If4() {
	if __ractx._ra92f18712Cond5() {
		__ractx._ra92f18712Then6()
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Cond8() bool {
	return !__ractx.v0.hasKind(__ractx.v4)
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Then9() {
	{
		__ractx.t2, __ractx.t3 = Capability{},
			fmt.Errorf("permission escalation: the child adds a kind the parent does not have: %q", __ractx.v4)
		panic(_ra92f18712Return)
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712If7() {
	if __ractx._ra92f18712Cond8() {
		__ractx._ra92f18712Then9()
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Loop3() {
	__ractx._ra92f18712If4()
	__ractx._ra92f18712If7()
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Range1() {
	__ractx._ra92f18712RangeValue2()
	for _, __ractx.v4 = range __ractx.t8 {
		if _ra92f18712RunLoop(1, func() {
			__ractx._ra92f18712Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Cond11() bool {
	return __ractx.v1.delegate && !__ractx.v0.delegate
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Then12() {
	{
		__ractx.t2, __ractx.t3 = Capability{}, fmt.Errorf("permission escalation: the child cannot add delegate capability")
		panic(_ra92f18712Return)
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712If10() {
	if __ractx._ra92f18712Cond11() {
		__ractx._ra92f18712Then12()
	}
}
func (__ractx *_ra92f18712Ctx) _ra92f18712Cond14() bool {
	return __ractx.v1.hasKind(KindDelegate) && !__ractx.v1.delegate
}
