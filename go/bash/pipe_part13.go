package bash

import (
	"errors"
	"fmt"
)

func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Cond22() bool {
	return __ractx.v4 >= len(__ractx.v0)
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Then23() {
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("cut -f needs a field list")
		panic(_ra3377a2e9Return)
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9If21() {
	if __ractx._ra3377a2e9Cond22() {
		__ractx._ra3377a2e9Then23()
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Step24() {
	__ractx.v6, __ractx.v7 = parseFields(__ractx.v0[__ractx.v4])
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Cond26() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Then27() {
	{
		__ractx.t1, __ractx.t2 = stage{}, __ractx.v7
		panic(_ra3377a2e9Return)
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9If25() {
	if __ractx._ra3377a2e9Cond26() {
		__ractx._ra3377a2e9Then27()
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Step28() {
	__ractx.v3.fields = __ractx.v6
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9CaseBody19() {
	__ractx._ra3377a2e9Step20()
	__ractx._ra3377a2e9If21()
	__ractx._ra3377a2e9Step24()
	__ractx._ra3377a2e9If25()
	__ractx._ra3377a2e9Step28()
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9SwitchDefault29() {
	{
		__ractx.t1, __ractx.t2 = stage{}, fmt.Errorf("cut flag not supported: %s", __ractx.v5)
		panic(_ra3377a2e9Return)
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Case30() {
	if __ractx._ra3377a2e9Case18() {
		__ractx._ra3377a2e9CaseBody19()
		return
	} else {
		__ractx._ra3377a2e9SwitchDefault29()
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Case31() {
	if __ractx._ra3377a2e9Case8() {
		__ractx._ra3377a2e9CaseBody9()
		return
	} else {
		__ractx._ra3377a2e9Case30()
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Switch7() {
	__ractx.t9 = __ractx.v5
	__ractx._ra3377a2e9Case31()
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Loop5() {
	__ractx._ra3377a2e9Step6()
	__ractx._ra3377a2e9Switch7()
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Post32() {
	__ractx.v4++
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9For2() {
	__ractx._ra3377a2e9Init3()
	for __ractx._ra3377a2e9Cond4() {
		if _ra3377a2e9RunLoop(1, func() {
			__ractx._ra3377a2e9Loop5()
		}) {
			return
		}
		__ractx._ra3377a2e9Post32()
	}
}
func (__ractx *_ra3377a2e9Ctx) _ra3377a2e9Cond34() bool {
	return len(__ractx.v3.fields) == 0
}
