package world

import "testing"

func TestEffectPairRoundTrip(t *testing.T) {
	__ractx := &_radf8ec899Ctx{v0: t}
	defer func() {
		value := recover()
		_radf8ec899RecoverReturn(value)
	}()
	defer func() {
		_radf8ec899RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _radf8ec899Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     []string
	v4     error
	v5     Effect
	v6     Pair
	v7     Effect
	v8     error
	v9     []string
	defers []func()
}

func (__ractx *_radf8ec899Ctx) _radf8ec899Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_radf8ec899Ctx) _radf8ec899IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.txt", []byte("before\n"))
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then5() {
	__ractx._radf8ec899Step6()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If2() {
	__ractx._radf8ec899IfInit4()
	if __ractx._radf8ec899Cond3() {
		__ractx._radf8ec899Then5()
	}
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step7() {
	__ractx.v3, __ractx.v4 = __ractx.v1.List()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then10() {
	__ractx._radf8ec899Step11()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If8() {
	if __ractx._radf8ec899Cond9() {
		__ractx._radf8ec899Then10()
	}
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step12() {
	__ractx.v5 = Effect{Tier: 1, Resource: "git", Identity: "head-old",
		Before: "head-old", After: "head-new",
		Compensation: "git -C . reset --hard head-old", Why: "the workspace was dirty before the run"}
	__ractx.v6, __ractx.v4 = EffectPair(__ractx.v5)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Cond14() bool {
	return __ractx.v4 != nil
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Step16() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_radf8ec899Ctx) _radf8ec899Then15() {
	__ractx._radf8ec899Step16()
}
func (__ractx *_radf8ec899Ctx) _radf8ec899If13() {
	if __ractx._radf8ec899Cond14() {
		__ractx._radf8ec899Then15()
	}
}
