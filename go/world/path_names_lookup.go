package world

import "strings"

func (c *cachedNames) lookup(name string) (exact bool, folded string) {
	__ractx := &_ra58409139Ctx{v0: c, v1: name}
	defer func() {
		value := recover()
		exact = __ractx.v2
		folded = __ractx.v3
		_ra58409139RecoverReturn(value)
	}()
	defer func() {
		_ra58409139RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra58409139Ctx struct {
	v0     *cachedNames
	v1     string
	v2     bool
	v3     string
	v4     bool
	v5     string
	v6     bool
	defers []func()
}

func (__ractx *_ra58409139Ctx) _ra58409139Cond2() bool {
	return __ractx.v4
}
func (__ractx *_ra58409139Ctx) _ra58409139IfInit3() {
	_, __ractx.v4 = __ractx.v0.exact[__ractx.v1]
}
func (__ractx *_ra58409139Ctx) _ra58409139Then4() {
	{
		__ractx.v2, __ractx.v3 = true, __ractx.v1
		panic(_ra58409139Return)
	}
}
func (__ractx *_ra58409139Ctx) _ra58409139If1() {
	__ractx._ra58409139IfInit3()
	if __ractx._ra58409139Cond2() {
		__ractx._ra58409139Then4()
	}
}
func (__ractx *_ra58409139Ctx) _ra58409139Cond6() bool {
	return __ractx.v6 && strings.EqualFold(__ractx.v5, __ractx.v1)
}
func (__ractx *_ra58409139Ctx) _ra58409139IfInit7() {
	__ractx.v5, __ractx.v6 = __ractx.v0.folded[strings.ToLower(__ractx.v1)]
}
func (__ractx *_ra58409139Ctx) _ra58409139Then8() {
	{
		__ractx.v2, __ractx.v3 = false, __ractx.v5
		panic(_ra58409139Return)
	}
}
func (__ractx *_ra58409139Ctx) _ra58409139If5() {
	__ractx._ra58409139IfInit7()
	if __ractx._ra58409139Cond6() {
		__ractx._ra58409139Then8()
	}
}
func (__ractx *_ra58409139Ctx) execute() {
	__ractx._ra58409139If1()
	__ractx._ra58409139If5()
	{
		__ractx.v2, __ractx.v3 = false, ""
		panic(_ra58409139Return)
	}
}

var _ra58409139Return = &struct{}{}

type _ra58409139Loop struct {
	id        int
	breakLoop bool
}

func _ra58409139RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra58409139RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra58409139Return {
		panic(value)
	}
}
