package world

import (
	"encoding/json"
	"errors"
)

func (__ractx *_ra836a5673Ctx) _ra836a5673Case16() {
	if __ractx._ra836a5673Case7() {
		__ractx._ra836a5673CaseBody8()
		return
	} else {
		__ractx._ra836a5673SwitchDefault15()
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Case17() {
	if __ractx._ra836a5673Case2() {
		__ractx._ra836a5673CaseBody3()
		return
	} else {
		__ractx._ra836a5673Case16()
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Switch1() {
	__ractx.t8 = __ractx.v0.Tier
	__ractx._ra836a5673Case17()
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Cond19() bool {
	return __ractx.v0.Resource == ""
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Then20() {
	{
		__ractx.t1, __ractx.t2 = Pair{},
			errors.New("effect has no resource: at least the kind of resource the ef"+"fect lands on must be known")
		panic(_ra836a5673Return)
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673If18() {
	if __ractx._ra836a5673Cond19() {
		__ractx._ra836a5673Then20()
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Step21() {
	__ractx.v3, __ractx.v4 = json.Marshal(__ractx.v0)
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Cond23() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Then24() {
	{
		__ractx.t1, __ractx.t2 = Pair{}, __ractx.v4
		panic(_ra836a5673Return)
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673If22() {
	if __ractx._ra836a5673Cond23() {
		__ractx._ra836a5673Then24()
	}
}
func (__ractx *_ra836a5673Ctx) _ra836a5673Step25() {
	__ractx.v5 = Op{Kind: KindExtEffect, Note: string(__ractx.v3)}
	__ractx.v6 = Op{Kind: KindExtEffectUndo, Note: string(__ractx.v3)}
}
func (__ractx *_ra836a5673Ctx) execute() {
	__ractx._ra836a5673Switch1()
	__ractx._ra836a5673If18()
	__ractx._ra836a5673Step21()
	__ractx._ra836a5673If22()
	__ractx._ra836a5673Step25()
	{
		__ractx.t1, __ractx.t2 = Pair{Forward: __ractx.v5, Inverse: __ractx.v6}, nil
		panic(_ra836a5673Return)
	}
}

var _ra836a5673Return = &struct{}{}

type _ra836a5673Loop struct {
	id        int
	breakLoop bool
}

func _ra836a5673RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra836a5673RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra836a5673Return {
		panic(value)
	}
}
func _ra836a5673RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra836a5673RecoverLoop(id, recover())
	}()
	fn()
	return
}
