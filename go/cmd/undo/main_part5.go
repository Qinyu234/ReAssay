package main

import (
	"fmt"
	"reassay/world"
)

func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then74() {
	{
		__ractx.t5 = __ractx.v21
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If72() {
	if __ractx._rafdb3cfb8Cond73() {
		__ractx._rafdb3cfb8Then74()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step75() {
	fmt.Printf("undid %d record(s), recorded as a new command (seq %d); undo"+"ing again redoes them.\n",
		__ractx.v20, __ractx.v22)
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then43() {
	__ractx._rafdb3cfb8If44()
	__ractx._rafdb3cfb8If48()
	{
		__ractx.v17 = *new([]world.Record)
	}
	__ractx._rafdb3cfb8For52()
	__ractx._rafdb3cfb8For61()
	__ractx._rafdb3cfb8Step67()
	__ractx._rafdb3cfb8If68()
	__ractx._rafdb3cfb8Step71()
	__ractx._rafdb3cfb8If72()
	__ractx._rafdb3cfb8Step75()
	{
		__ractx.t5 = nil
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If41() {
	if __ractx._rafdb3cfb8Cond42() {
		__ractx._rafdb3cfb8Then43()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8RangeValue77() {
	__ractx.t27 = __ractx.v9[len(__ractx.v9)-min(__ractx.v1, len(__ractx.v9)):]
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step79() {
	fmt.Printf("undo %d\t%s\n", __ractx.v23.Seq, __ractx.v23.Cmd)
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Loop78() {
	__ractx._rafdb3cfb8Step79()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Range76() {
	__ractx._rafdb3cfb8RangeValue77()
	for _, __ractx.v23 = range __ractx.t27 {
		if _rafdb3cfb8RunLoop(4, func() {
			__ractx._rafdb3cfb8Loop78()
		}) {
			return
		}
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step80() {
	__ractx.v24, __ractx.v7 = __ractx.v8.UndoN(__ractx.v6, __ractx.v1)
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond82() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then83() {
	{
		__ractx.t5 = __ractx.v7
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If81() {
	if __ractx._rafdb3cfb8Cond82() {
		__ractx._rafdb3cfb8Then83()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step84() {
	fmt.Printf("undid %d record(s), recorded as a new command (seq %d); undo"+"ing again redoes them.\n",
		__ractx.v1, __ractx.v24.Seq)
}
