package gate

import (
	"path/filepath"
	"testing"
)

func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Then16() {
	__ractx._ra3d8bcf95Step17()
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95If14() {
	if __ractx._ra3d8bcf95Cond15() {
		__ractx._ra3d8bcf95Then16()
	}
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Step18() {
	__ractx.v2 = __ractx.v6
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95Loop8() {
	__ractx._ra3d8bcf95If9()
	__ractx._ra3d8bcf95Step13()
	__ractx._ra3d8bcf95If14()
	__ractx._ra3d8bcf95Step18()
}
func (__ractx *_ra3d8bcf95Ctx) _ra3d8bcf95For7() {
	for {
		if _ra3d8bcf95RunLoop(1, func() {
			__ractx._ra3d8bcf95Loop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra3d8bcf95Ctx) execute() {
	__ractx._ra3d8bcf95Step1()
	__ractx._ra3d8bcf95Step2()
	__ractx._ra3d8bcf95If3()
	__ractx._ra3d8bcf95For7()
}

var _ra3d8bcf95Return = &struct{}{}

type _ra3d8bcf95Loop struct {
	id        int
	breakLoop bool
}

func _ra3d8bcf95RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3d8bcf95RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3d8bcf95Return {
		panic(value)
	}
}
func _ra3d8bcf95RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3d8bcf95RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3d8bcf95RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3d8bcf95Loop)
	if !_ra3d8bcf95LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3d8bcf95LoopMatches(signal _ra3d8bcf95Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3d8bcf95All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3d8bcf95Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func relPath(t *testing.T, root, path string) string {
	t.Helper()
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.ToSlash(path)
	}
	return filepath.ToSlash(rel)
}
