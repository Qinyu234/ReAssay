package bash

import (
	"fmt"
	"reassay/world"
)

func (__ractx *_racc88c6f5Ctx) _racc88c6f5CaseBody29() {
	__ractx._racc88c6f5If30()
	__ractx._racc88c6f5Step33()
	{
		__ractx.t3 = []world.Op{{Kind: world.KindSedSubst,
			Path: __ractx.v1, From: __ractx.v2.from, To: __ractx.v11, Content: []byte(__ractx.v2.text)}}
		panic(_racc88c6f5Return)
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Case34() bool {
	return __ractx.t13 == sedAppend
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Cond37() bool {
	return __ractx.v2.from > __ractx.v4
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Then38() {
	{
		__ractx.t3 = nil
		panic(_racc88c6f5Return)
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5If36() {
	if __ractx._racc88c6f5Cond37() {
		__ractx._racc88c6f5Then38()
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5CaseBody35() {
	__ractx._racc88c6f5If36()
	{
		__ractx.t3 = []world.Op{{Kind: world.KindSedInsert,
			Path: __ractx.v1, After: __ractx.v2.from, Content: []byte(__ractx.v2.text)}}
		panic(_racc88c6f5Return)
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Case39() bool {
	return __ractx.t13 == sedInsert
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Cond42() bool {
	return __ractx.v2.from > __ractx.v4
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Then43() {
	{
		__ractx.t3 = nil
		panic(_racc88c6f5Return)
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5If41() {
	if __ractx._racc88c6f5Cond42() {
		__ractx._racc88c6f5Then43()
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5CaseBody40() {
	__ractx._racc88c6f5If41()
	{
		__ractx.t3 = []world.Op{{Kind: world.KindSedInsert,
			Path: __ractx.v1, After: __ractx.v2.from - 1, Content: []byte(__ractx.v2.text)}}
		panic(_racc88c6f5Return)
	}
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Step45() {
	panic(fmt.Sprintf("unreachable sed kind %d", __ractx.v2.kind))
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5SwitchDefault44() {
	__ractx._racc88c6f5Step45()
}
func (__ractx *_racc88c6f5Ctx) _racc88c6f5Case46() {
	if __ractx._racc88c6f5Case39() {
		__ractx._racc88c6f5CaseBody40()
		return
	} else {
		__ractx._racc88c6f5SwitchDefault44()
	}
}
