package filesystem

import (
	"fmt"
	"reassay/bash"
	"reassay/world"
	"time"
)

func (__ractx *_ra3108017eCtx) _ra3108017eCond17() bool {
	return __ractx.v7 == nil
}
func (__ractx *_ra3108017eCtx) _ra3108017eStep19() {
	__ractx.v8 = world.DigestOf([]byte(__ractx.v6))
}
func (__ractx *_ra3108017eCtx) _ra3108017eThen18() {
	__ractx._ra3108017eStep19()
}
func (__ractx *_ra3108017eCtx) _ra3108017eIf16() {
	if __ractx._ra3108017eCond17() {
		__ractx._ra3108017eThen18()
	}
}
func (__ractx *_ra3108017eCtx) _ra3108017eStep20() {
	__ractx.v0.rw.RUnlock()
}
func (__ractx *_ra3108017eCtx) _ra3108017eCond22() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra3108017eCtx) _ra3108017eStep24() {
	__ractx.v7 = bash.HideHostRootWorld(__ractx.v0.world, fmt.Errorf("read: %s: %w", __ractx.v1, __ractx.v7))
}
func (__ractx *_ra3108017eCtx) _ra3108017eThen23() {
	__ractx._ra3108017eStep24()
	{
		__ractx.t4 = Reply{Err: __ractx.v7, Exit: 1, Wall: time.Since(__ractx.v5)}
		panic(_ra3108017eReturn)
	}
}
func (__ractx *_ra3108017eCtx) _ra3108017eIf21() {
	if __ractx._ra3108017eCond22() {
		__ractx._ra3108017eThen23()
	}
}
func (__ractx *_ra3108017eCtx) _ra3108017eStep25() {
	__ractx.v9, __ractx.v10 = numberLines(__ractx.v6, __ractx.v2, __ractx.v3)
}
func (__ractx *_ra3108017eCtx) _ra3108017eStep26() {
	__ractx.v11 = Read{Path: __ractx.v1, Digest: __ractx.v8,
		Bytes: len(__ractx.v6), Lines: __ractx.v10, Offset: __ractx.v2, Limit: __ractx.v3, Via: "read"}
}
func (__ractx *_ra3108017eCtx) execute() {
	__ractx._ra3108017eStep1()
	__ractx._ra3108017eIf2()
	__ractx._ra3108017eIf6()
	__ractx._ra3108017eIf10()
	__ractx._ra3108017eStep14()
	__ractx._ra3108017eStep15()
	{
		__ractx.v8 = *new(string)
	}
	__ractx._ra3108017eIf16()
	__ractx._ra3108017eStep20()
	__ractx._ra3108017eIf21()
	__ractx._ra3108017eStep25()
	__ractx._ra3108017eStep26()
	{
		__ractx.t4 = Reply{Output: __ractx.v9, Reads: []Read{__ractx.v11}, Wall: time.Since(__ractx.v5)}
		panic(_ra3108017eReturn)
	}
}

var _ra3108017eReturn = &struct{}{}

type _ra3108017eLoop struct {
	id        int
	breakLoop bool
}

func _ra3108017eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3108017eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3108017eReturn {
		panic(value)
	}
}
func _ra3108017eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3108017eRecoverLoop(id, recover())
	}()
	fn()
	return
}
