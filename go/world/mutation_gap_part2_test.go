package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Cond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Step21() {
	__ractx.v0.Fatalf("list: %v", __ractx.v6)
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Then20() {
	__ractx._rae8e8a8f3Step21()
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3If18() {
	if __ractx._rae8e8a8f3Cond19() {
		__ractx._rae8e8a8f3Then20()
	}
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Cond23() bool {
	return len(__ractx.v5) != 0
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Step25() {
	__ractx.v0.Fatalf("a failed append left files in the world: %v", __ractx.v5)
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Then24() {
	__ractx._rae8e8a8f3Step25()
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3If22() {
	if __ractx._rae8e8a8f3Cond23() {
		__ractx._rae8e8a8f3Then24()
	}
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Cond27() bool {
	return !errors.Is(__ractx.v7, fs.ErrNotExist)
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3IfInit28() {
	_, __ractx.v7 = os.Lstat(filepath.Join(__ractx.v1.Root(), "missing.txt"))
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Step30() {
	__ractx.v0.Fatalf("a failed append left files on disk: %v", __ractx.v7)
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Then29() {
	__ractx._rae8e8a8f3Step30()
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3If26() {
	__ractx._rae8e8a8f3IfInit28()
	if __ractx._rae8e8a8f3Cond27() {
		__ractx._rae8e8a8f3Then29()
	}
}
func (__ractx *_rae8e8a8f3Ctx) execute() {
	__ractx._rae8e8a8f3Step1()
	__ractx._rae8e8a8f3If2()
	__ractx._rae8e8a8f3If12()
	__ractx._rae8e8a8f3Step17()
	__ractx._rae8e8a8f3If18()
	__ractx._rae8e8a8f3If22()
	__ractx._rae8e8a8f3If26()
}

var _rae8e8a8f3Return = &struct{}{}

type _rae8e8a8f3Loop struct {
	id        int
	breakLoop bool
}

func _rae8e8a8f3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae8e8a8f3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae8e8a8f3Return {
		panic(value)
	}
}
func _rae8e8a8f3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae8e8a8f3RecoverLoop(id, recover())
	}()
	fn()
	return
}
