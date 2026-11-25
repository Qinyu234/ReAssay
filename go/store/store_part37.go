package store

import (
	"encoding/json"
	"fmt"
)

func (__ractx *_raae57a9d0Ctx) _raae57a9d0Then15() {
	{
		__ractx.t2 = __ractx.v8
		panic(_raae57a9d0Return)
	}
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0If13() {
	if __ractx._raae57a9d0Cond14() {
		__ractx._raae57a9d0Then15()
	}
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Cond17() bool {
	return __ractx.v7.Next()
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Cond20() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0IfInit21() {
	__ractx.v11 = __ractx.v7.Scan(&__ractx.v9, &__ractx.v10)
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Then22() {
	{
		__ractx.t2 = __ractx.v11
		panic(_raae57a9d0Return)
	}
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0If19() {
	__ractx._raae57a9d0IfInit21()
	if __ractx._raae57a9d0Cond20() {
		__ractx._raae57a9d0Then22()
	}
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Cond24() bool {
	return __ractx.v13 != nil
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0IfInit25() {
	__ractx.v13 = json.Unmarshal([]byte(__ractx.v10), &__ractx.v12)
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Then26() {
	{
		__ractx.t2 = fmt.Errorf("events for session %s are not valid JSON: %w", __ractx.v9, __ractx.v13)
		panic(_raae57a9d0Return)
	}
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0If23() {
	__ractx._raae57a9d0IfInit25()
	if __ractx._raae57a9d0Cond24() {
		__ractx._raae57a9d0Then26()
	}
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Step27() {
	__ractx.v5[__ractx.v9].Events = append(__ractx.v5[__ractx.v9].Events, __ractx.v12)
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0Loop18() {
	{
		__ractx.v9 = *new(string)
		__ractx.v10 = *new(string)
	}
	__ractx._raae57a9d0If19()
	{
		__ractx.v12 = *new(Event)
	}
	__ractx._raae57a9d0If23()
	__ractx._raae57a9d0Step27()
}
func (__ractx *_raae57a9d0Ctx) _raae57a9d0For16() {
	for __ractx._raae57a9d0Cond17() {
		if _raae57a9d0RunLoop(2, func() {
			__ractx._raae57a9d0Loop18()
		}) {
			return
		}
	}
}
