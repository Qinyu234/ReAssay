package world

import (
	"encoding/json"
	"fmt"
	"strings"
)

func ParseEffect(op Op) (result1 Effect, result2 error) {
	__ractx := &_rac1aa72f9Ctx{v0: op}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rac1aa72f9RecoverReturn(value)
	}()
	defer func() {
		_rac1aa72f9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac1aa72f9Ctx struct {
	v0     Op
	t1     Effect
	t2     error
	v3     Effect
	v4     error
	defers []func()
}

func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9Cond2() bool {
	return strings.TrimSpace(__ractx.v0.Note) == ""
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9Then3() {
	{
		__ractx.t1, __ractx.t2 = Effect{},
			fmt.Errorf("%s has no Note: it only records what happened outside the wo"+"rld; without it nothing holds",
				__ractx.v0.Kind)
		panic(_rac1aa72f9Return)
	}
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9If1() {
	if __ractx._rac1aa72f9Cond2() {
		__ractx._rac1aa72f9Then3()
	}
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9IfInit6() {
	__ractx.v4 = json.Unmarshal([]byte(__ractx.v0.Note), &__ractx.v3)
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9Then7() {
	{
		__ractx.t1, __ractx.t2 = Effect{}, fmt.Errorf("%s Note is not valid JSON: %w", __ractx.v0.Kind, __ractx.v4)
		panic(_rac1aa72f9Return)
	}
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9If4() {
	__ractx._rac1aa72f9IfInit6()
	if __ractx._rac1aa72f9Cond5() {
		__ractx._rac1aa72f9Then7()
	}
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9Cond9() bool {
	return __ractx.v3.Tier != 1 && __ractx.v3.Tier != 2
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9Then10() {
	{
		__ractx.t1, __ractx.t2 = Effect{},
			fmt.Errorf("%s Note has tier = %d; only 1 or 2 is accepted", __ractx.v0.Kind, __ractx.v3.Tier)
		panic(_rac1aa72f9Return)
	}
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9If8() {
	if __ractx._rac1aa72f9Cond9() {
		__ractx._rac1aa72f9Then10()
	}
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9Cond12() bool {
	return __ractx.v3.Resource == ""
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9Then13() {
	{
		__ractx.t1, __ractx.t2 = Effect{}, fmt.Errorf("%s Note has no resource", __ractx.v0.Kind)
		panic(_rac1aa72f9Return)
	}
}
func (__ractx *_rac1aa72f9Ctx) _rac1aa72f9If11() {
	if __ractx._rac1aa72f9Cond12() {
		__ractx._rac1aa72f9Then13()
	}
}
