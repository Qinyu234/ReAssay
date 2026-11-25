package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func (__ractx *_rae08637b1Ctx) _rae08637b1If36() {
	__ractx._rae08637b1IfInit38()
	if __ractx._rae08637b1Cond37() {
		__ractx._rae08637b1Then39()
	}
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Cond42() bool {
	return !errors.Is(__ractx.v12, fs.ErrNotExist)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1IfInit43() {
	_, __ractx.v12 = os.Lstat(filepath.Join(__ractx.v2, "evil.txt"))
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step45() {
	__ractx.v0.Fatalf("write escaped through junction: %v", __ractx.v12)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Then44() {
	__ractx._rae08637b1Step45()
}
func (__ractx *_rae08637b1Ctx) _rae08637b1If41() {
	__ractx._rae08637b1IfInit43()
	if __ractx._rae08637b1Cond42() {
		__ractx._rae08637b1Then44()
	}
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Cond47() bool {
	return __ractx.v13 || !errors.Is(__ractx.v14, ErrEscapes)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1IfInit48() {
	__ractx.v13, __ractx.v14 = __ractx.v1.ExistsFile("link/secret.txt")
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step50() {
	__ractx.v0.Fatalf("ExistsFile through junction = %v, %v", __ractx.v13, __ractx.v14)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Then49() {
	__ractx._rae08637b1Step50()
}
func (__ractx *_rae08637b1Ctx) _rae08637b1If46() {
	__ractx._rae08637b1IfInit48()
	if __ractx._rae08637b1Cond47() {
		__ractx._rae08637b1Then49()
	}
}
func (__ractx *_rae08637b1Ctx) execute() {
	__ractx._rae08637b1Step1()
	__ractx._rae08637b1If2()
	__ractx._rae08637b1Step7()
	__ractx._rae08637b1If8()
	{
		deferFn := os.Remove
		var deferArg0 string = __ractx.v4
		__ractx.defers = append(__ractx.defers, func() {
			deferFn(deferArg0)
		})
	}
	__ractx._rae08637b1Step13()
	__ractx._rae08637b1If14()
	__ractx._rae08637b1If18()
	__ractx._rae08637b1If22()
	__ractx._rae08637b1If26()
	__ractx._rae08637b1If31()
	__ractx._rae08637b1If36()
	__ractx._rae08637b1If41()
	__ractx._rae08637b1If46()
}

var _rae08637b1Return = &struct{}{}

type _rae08637b1Loop struct {
	id        int
	breakLoop bool
}

func _rae08637b1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae08637b1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae08637b1Return {
		panic(value)
	}
}
func _rae08637b1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae08637b1RecoverLoop(id, recover())
	}()
	fn()
	return
}
