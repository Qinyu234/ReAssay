package filesystem

import (
	"os"
	"path/filepath"
)

func (__ractx *_ra285c1380Ctx) _ra285c1380Then24() {
	__ractx._ra285c1380Step25()
}
func (__ractx *_ra285c1380Ctx) _ra285c1380If22() {
	if __ractx._ra285c1380Cond23() {
		__ractx._ra285c1380Then24()
	}
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step26() {
	undoAll(__ractx.v0, __ractx.v3, __ractx.v4, __ractx.v5)
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step27() {
	__ractx.v9, __ractx.v6 = os.ReadFile(filepath.Join(__ractx.v3.Root(), "p.go"))
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Cond29() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step31() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Then30() {
	__ractx._ra285c1380Step31()
}
func (__ractx *_ra285c1380Ctx) _ra285c1380If28() {
	if __ractx._ra285c1380Cond29() {
		__ractx._ra285c1380Then30()
	}
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Cond33() bool {
	return string(__ractx.v9) != __ractx.v1
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Step35() {
	__ractx.v0.Fatalf("bytes differ after undo: %q", __ractx.v9)
}
func (__ractx *_ra285c1380Ctx) _ra285c1380Then34() {
	__ractx._ra285c1380Step35()
}
func (__ractx *_ra285c1380Ctx) _ra285c1380If32() {
	if __ractx._ra285c1380Cond33() {
		__ractx._ra285c1380Then34()
	}
}
func (__ractx *_ra285c1380Ctx) execute() {
	__ractx._ra285c1380Step1()
	__ractx._ra285c1380Step2()
	__ractx._ra285c1380Step3()
	__ractx._ra285c1380If4()
	__ractx._ra285c1380Step8()
	__ractx._ra285c1380If9()
	__ractx._ra285c1380If13()
	__ractx._ra285c1380Step17()
	__ractx._ra285c1380If18()
	__ractx._ra285c1380If22()
	__ractx._ra285c1380Step26()
	__ractx._ra285c1380Step27()
	__ractx._ra285c1380If28()
	__ractx._ra285c1380If32()
}

var _ra285c1380Return = &struct{}{}

type _ra285c1380Loop struct {
	id        int
	breakLoop bool
}

func _ra285c1380RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra285c1380RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra285c1380Return {
		panic(value)
	}
}
func _ra285c1380RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra285c1380RecoverLoop(id, recover())
	}()
	fn()
	return
}
