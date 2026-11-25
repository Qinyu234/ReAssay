package main

import (
	"fmt"
	"reassay/world"
)

func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond54() bool {
	return __ractx.v18 >= 0 && __ractx.v9[__ractx.v18].Group == __ractx.v3
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond57() bool {
	return __ractx.v3 == "" && __ractx.v9[__ractx.v18].Kind == world.KindUndo
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then58() {
	panic(_rafdb3cfb8Loop{id: 2, breakLoop: true})
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If56() {
	if __ractx._rafdb3cfb8Cond57() {
		__ractx._rafdb3cfb8Then58()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step59() {
	__ractx.v17 = append(__ractx.v17, __ractx.v9[__ractx.v18])
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Loop55() {
	__ractx._rafdb3cfb8If56()
	__ractx._rafdb3cfb8Step59()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Post60() {
	__ractx.v18--
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8For52() {
	__ractx._rafdb3cfb8Init53()
	for __ractx._rafdb3cfb8Cond54() {
		if _rafdb3cfb8RunLoop(2, func() {
			__ractx._rafdb3cfb8Loop55()
		}) {
			return
		}
		__ractx._rafdb3cfb8Post60()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Init62() {
	__ractx.v19 = len(__ractx.v17) - 1
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond63() bool {
	return __ractx.v19 >= 0
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step65() {
	fmt.Printf("undo %d\t%s\n", __ractx.v17[__ractx.v19].Seq, __ractx.v17[__ractx.v19].Cmd)
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Loop64() {
	__ractx._rafdb3cfb8Step65()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Post66() {
	__ractx.v19--
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8For61() {
	__ractx._rafdb3cfb8Init62()
	for __ractx._rafdb3cfb8Cond63() {
		if _rafdb3cfb8RunLoop(3, func() {
			__ractx._rafdb3cfb8Loop64()
		}) {
			return
		}
		__ractx._rafdb3cfb8Post66()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step67() {
	__ractx.v20, __ractx.v21 = __ractx.v8.UndoGroup(__ractx.v6, __ractx.v3)
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond69() bool {
	return __ractx.v21 != nil
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Then70() {
	{
		__ractx.t5 = __ractx.v21
		panic(_rafdb3cfb8Return)
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8If68() {
	if __ractx._rafdb3cfb8Cond69() {
		__ractx._rafdb3cfb8Then70()
	}
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Step71() {
	__ractx.v22, __ractx.v21 = __ractx.v8.Head()
}
func (__ractx *_rafdb3cfb8Ctx) _rafdb3cfb8Cond73() bool {
	return __ractx.v21 != nil
}
