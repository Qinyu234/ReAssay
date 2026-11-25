package store

import "strings"

func (__ractx *_race22dce9Ctx) _race22dce9RangeValue75() {
	__ractx.t21 = []string{"reasoning", "cost_usd", "price_version", "compact"}
}
func (__ractx *_race22dce9Ctx) _race22dce9Cond78() bool {
	return strings.Contains(string(__ractx.v17), `"`+__ractx.v18+`"`)
}
func (__ractx *_race22dce9Ctx) _race22dce9Step80() {
	__ractx.v0.Fatalf("zero-value field %s was written to JSON: %s", __ractx.v18, __ractx.v17)
}
func (__ractx *_race22dce9Ctx) _race22dce9Then79() {
	__ractx._race22dce9Step80()
}
func (__ractx *_race22dce9Ctx) _race22dce9If77() {
	if __ractx._race22dce9Cond78() {
		__ractx._race22dce9Then79()
	}
}
func (__ractx *_race22dce9Ctx) _race22dce9Loop76() {
	__ractx._race22dce9If77()
}
func (__ractx *_race22dce9Ctx) _race22dce9Range74() {
	__ractx._race22dce9RangeValue75()
	for _, __ractx.v18 = range __ractx.t21 {
		if _race22dce9RunLoop(2, func() {
			__ractx._race22dce9Loop76()
		}) {
			return
		}
	}
}
func (__ractx *_race22dce9Ctx) execute() {
	__ractx._race22dce9Step1()
	__ractx._race22dce9Step2()
	__ractx._race22dce9Step3()
	__ractx._race22dce9If4()
	__ractx._race22dce9Step8()
	__ractx._race22dce9If9()
	__ractx._race22dce9If14()
	__ractx._race22dce9Step19()
	{
		deferFn := __ractx.v2.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._race22dce9Step20()
	__ractx._race22dce9If21()
	__ractx._race22dce9If25()
	__ractx._race22dce9Step29()
	__ractx._race22dce9If30()
	__ractx._race22dce9If34()
	__ractx._race22dce9Step38()
	__ractx._race22dce9If39()
	__ractx._race22dce9If43()
	{
		__ractx.v11 = *new(string)
	}
	__ractx._race22dce9If47()
	__ractx._race22dce9Range52()
	__ractx._race22dce9Step59()
	{
		__ractx.v15 = *new(Event)
	}
	__ractx._race22dce9If60()
	__ractx._race22dce9If65()
	__ractx._race22dce9Step69()
	__ractx._race22dce9If70()
	__ractx._race22dce9Range74()
}

var _race22dce9Return = &struct{}{}

type _race22dce9Loop struct {
	id        int
	breakLoop bool
}

func _race22dce9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _race22dce9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _race22dce9Return {
		panic(value)
	}
}
func _race22dce9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _race22dce9RecoverLoop(id, recover())
	}()
	fn()
	return
}
