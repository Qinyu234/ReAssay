package main

import (
	"reassay/llm"
	"reassay/store"
)

func (__ractx *_ra5711ae89Ctx) _ra5711ae89Step12() {
	__ractx.v12 = toEvents(__ractx.v11, &llm.Response{}, __ractx.v7, store.LastID(__ractx.v1), __ractx.v6)
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89Cond14() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra5711ae89Ctx) _ra5711ae89IfInit15() {
	__ractx.v13 = __ractx.v0.Append(__ractx.v12...)
}
