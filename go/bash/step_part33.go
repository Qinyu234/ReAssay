package bash

import (
	"errors"
	"strings"
)

func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeCond12() bool {
	return len(__ractx.v4) == 0
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeThen13() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("sed -i needs SCRIPT FILE")
		panic(_raa7c5eaeeReturn)
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeIf11() {
	if __ractx._raa7c5eaeeCond12() {
		__ractx._raa7c5eaeeThen13()
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep14() {
	__ractx.v7 = __ractx.v4[len(__ractx.v4)-1]
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeCond16() bool {
	return __ractx.v7 == ""
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeThen17() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("sed -i needs SCRIPT FILE")
		panic(_raa7c5eaeeReturn)
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeIf15() {
	if __ractx._raa7c5eaeeCond16() {
		__ractx._raa7c5eaeeThen17()
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep18() {
	__ractx.v8 = __ractx.v4[:len(__ractx.v4)-1]
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep19() {
	__ractx.v10 = func() {
		if len(__ractx.v9) == 0 {
			return
		}
		__ractx.v5 = append(__ractx.v5, splitScripts(strings.Join(__ractx.v9, " "))...)
		__ractx.v9 = nil
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeInit21() {
	__ractx.v11 = 0
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeCond22() bool {
	return __ractx.v11 < len(__ractx.v8)
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep24() {
	__ractx.v12 = __ractx.v8[__ractx.v11]
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeCond26() bool {
	return __ractx.v12 == "-e"
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep28() {
	__ractx.v11++
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeCond30() bool {
	return __ractx.v11 >= len(__ractx.v8)
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeThen31() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("sed -e needs a script")
		panic(_raa7c5eaeeReturn)
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeIf29() {
	if __ractx._raa7c5eaeeCond30() {
		__ractx._raa7c5eaeeThen31()
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep32() {
	__ractx.v10()
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep33() {
	__ractx.v5 = append(__ractx.v5, splitScripts(__ractx.v8[__ractx.v11])...)
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeThen27() {
	__ractx._raa7c5eaeeStep28()
	__ractx._raa7c5eaeeIf29()
	__ractx._raa7c5eaeeStep32()
	__ractx._raa7c5eaeeStep33()
	panic(_raa7c5eaeeLoop{id: 1, breakLoop: false})
}
