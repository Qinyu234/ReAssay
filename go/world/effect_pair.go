package world

import (
	"errors"
	"fmt"
)

func EffectPair(e Effect) (result1 Pair, result2 error) {
	__ractx := &_ra836a5673Ctx{v0: e}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra836a5673RecoverReturn(value)
	}()
	defer func() {
		_ra836a5673RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra836a5673Ctx struct {
	v0     Effect
	t1     Pair
	t2     error
	v3     []byte
	v4     error
	v5     Op
	v6     Op
	defers []func()
	t8     int
}

func (__ractx *_ra836a5673Ctx) _ra836a5673Case2() bool {
	return __ractx.t8 == 1
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Cond5() bool {
	return __ractx.v0.Compensation == ""
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Then6() {
	{
		__ractx.t1, __ractx.t2 = Pair{},
			errors.New("tier 1 must specify a compensation: claiming it can be compe"+"nsated without saying how is useless")
		panic(_ra836a5673Return)
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673If4() {
	if __ractx._ra836a5673Cond5() {
		__ractx._ra836a5673Then6()
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673CaseBody3() {
	__ractx._ra836a5673If4()
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Case7() bool {
	return __ractx.t8 == 2
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Cond10() bool {
	return __ractx.v0.Compensation != ""
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Then11() {
	{
		__ractx.t1, __ractx.t2 = Pair{},
			fmt.Errorf("tier 2 is truly irreversible and must not specify a compensation: %q", __ractx.v0.Compensation)
		panic(_ra836a5673Return)
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673If9() {
	if __ractx._ra836a5673Cond10() {
		__ractx._ra836a5673Then11()
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Cond13() bool {
	return __ractx.v0.Why == ""
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Then14() {
	{
		__ractx.t1, __ractx.t2 = Pair{}, errors.New("tier 2 must explain Why: if it cannot be compensated, say why")
		panic(_ra836a5673Return)
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673If12() {
	if __ractx._ra836a5673Cond13() {
		__ractx._ra836a5673Then14()
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673CaseBody8() {
	__ractx._ra836a5673If9()
	__ractx._ra836a5673If12()
}
func (__ractx *_ra836a5673Ctx) _ra836a5673SwitchDefault15() {
	{
		__ractx.t1, __ractx.t2 = Pair{},
			fmt.Errorf("tier = %d; only 1 (locally compensable) or 2 (truly irreversible) is accepted", __ractx.v0.Tier)
		panic(_ra836a5673Return)
	}
}
