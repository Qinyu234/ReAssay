package world

import "reflect"

func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep41() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen40() {
	__ractx._rad6b45c5aStep41()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf38() {
	if __ractx._rad6b45c5aCond39() {
		__ractx._rad6b45c5aThen40()
	}
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond43() bool {
	return __ractx.v11 != nil
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIfInit44() {
	_, __ractx.v11 = __ractx.v1.MergeExternal(__ractx.v4, __ractx.v9)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep46() {
	__ractx.v0.Fatal(__ractx.v11)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen45() {
	__ractx._rad6b45c5aStep46()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf42() {
	__ractx._rad6b45c5aIfInit44()
	if __ractx._rad6b45c5aCond43() {
		__ractx._rad6b45c5aThen45()
	}
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep47() {
	__ractx.v12, __ractx.v5 = __ractx.v1.snapshot()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond49() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep51() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen50() {
	__ractx._rad6b45c5aStep51()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf48() {
	if __ractx._rad6b45c5aCond49() {
		__ractx._rad6b45c5aThen50()
	}
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond53() bool {
	return !reflect.DeepEqual(__ractx.v10, __ractx.v12)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep55() {
	__ractx.v0.Fatalf("reconciliation touched the disk:\nbefore %v\nafter  %v", keys(__ractx.v10), keys(__ractx.v12))
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen54() {
	__ractx._rad6b45c5aStep55()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf52() {
	if __ractx._rad6b45c5aCond53() {
		__ractx._rad6b45c5aThen54()
	}
}
func (__ractx *_rad6b45c5aCtx) execute() {
	__ractx._rad6b45c5aStep1()
	__ractx._rad6b45c5aIf2()
	__ractx._rad6b45c5aIf7()
	__ractx._rad6b45c5aStep12()
	__ractx._rad6b45c5aIf13()
	__ractx._rad6b45c5aIf17()
	__ractx._rad6b45c5aIf22()
	__ractx._rad6b45c5aIf27()
	__ractx._rad6b45c5aStep32()
	__ractx._rad6b45c5aIf33()
	__ractx._rad6b45c5aStep37()
	__ractx._rad6b45c5aIf38()
	__ractx._rad6b45c5aIf42()
	__ractx._rad6b45c5aStep47()
	__ractx._rad6b45c5aIf48()
	__ractx._rad6b45c5aIf52()
}

var _rad6b45c5aReturn = &struct{}{}

type _rad6b45c5aLoop struct {
	id        int
	breakLoop bool
}
