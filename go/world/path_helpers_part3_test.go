package world

import (
	"path/filepath"
	"strings"
)

func (__ractx *_ra376002a4Ctx) _ra376002a4Then34() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v12
		panic(_ra376002a4Return)
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4If32() {
	if __ractx._ra376002a4Cond33() {
		__ractx._ra376002a4Then34()
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Cond36() bool {
	return __ractx.v11 != __ractx.v0.root && !strings.HasPrefix(__ractx.v11, __ractx.v0.root+string(filepath.Separator))
}
func (__ractx *_ra376002a4Ctx) _ra376002a4Then37() {
	{
		__ractx.t2, __ractx.t3 = "", ErrEscapes
		panic(_ra376002a4Return)
	}
}
func (__ractx *_ra376002a4Ctx) _ra376002a4If35() {
	if __ractx._ra376002a4Cond36() {
		__ractx._ra376002a4Then37()
	}
}
func (__ractx *_ra376002a4Ctx) execute() {
	__ractx._ra376002a4If1()
	__ractx._ra376002a4Step4()
	__ractx._ra376002a4If5()
	__ractx._ra376002a4Range8()
	__ractx._ra376002a4Step14()
	__ractx._ra376002a4Range15()
	__ractx._ra376002a4Step31()
	__ractx._ra376002a4If32()
	__ractx._ra376002a4If35()
	{
		__ractx.t2, __ractx.t3 = filepath.Join(__ractx.v11, __ractx.v4[len(__ractx.v4)-1]), nil
		panic(_ra376002a4Return)
	}
}

var _ra376002a4Return = &struct{}{}

type _ra376002a4Loop struct {
	id        int
	breakLoop bool
}

func _ra376002a4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra376002a4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra376002a4Return {
		panic(value)
	}
}
func _ra376002a4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra376002a4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra376002a4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra376002a4Loop)
	if !_ra376002a4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra376002a4LoopMatches(signal _ra376002a4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra376002a4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra376002a4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
