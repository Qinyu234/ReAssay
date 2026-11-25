package filesystem

import (
	"os"
	"path/filepath"
)

func (__ractx *_rada4371d6Ctx) _rada4371d6Step31() {
	undoAll(__ractx.v0, __ractx.v3, __ractx.v4, __ractx.v5)
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Cond33() bool {
	return __ractx.v10 == nil
}
func (__ractx *_rada4371d6Ctx) _rada4371d6IfInit34() {
	_, __ractx.v10 = os.Stat(filepath.Join(__ractx.v3.Root(), "out.txt"))
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Step36() {
	__ractx.v0.Fatal("out.txt still exists after undo")
}
func (__ractx *_rada4371d6Ctx) _rada4371d6Then35() {
	__ractx._rada4371d6Step36()
}
func (__ractx *_rada4371d6Ctx) _rada4371d6If32() {
	__ractx._rada4371d6IfInit34()
	if __ractx._rada4371d6Cond33() {
		__ractx._rada4371d6Then35()
	}
}
func (__ractx *_rada4371d6Ctx) execute() {
	__ractx._rada4371d6Step1()
	__ractx._rada4371d6Step2()
	__ractx._rada4371d6Step3()
	__ractx._rada4371d6If4()
	__ractx._rada4371d6Step8()
	__ractx._rada4371d6If9()
	__ractx._rada4371d6If13()
	__ractx._rada4371d6Step17()
	__ractx._rada4371d6If18()
	__ractx._rada4371d6If22()
	__ractx._rada4371d6If26()
	__ractx._rada4371d6Step31()
	__ractx._rada4371d6If32()
}

var _rada4371d6Return = &struct{}{}

type _rada4371d6Loop struct {
	id        int
	breakLoop bool
}

func _rada4371d6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rada4371d6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rada4371d6Return {
		panic(value)
	}
}
func _rada4371d6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rada4371d6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rada4371d6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rada4371d6Loop)
	if !_rada4371d6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rada4371d6LoopMatches(signal _rada4371d6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rada4371d6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rada4371d6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
