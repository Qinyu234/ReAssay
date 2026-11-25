package shell

import (
	"fmt"
	"os"
	"path/filepath"
)

func (__ractx *_ra7de4af31Ctx) _ra7de4af31If2() {
	if __ractx._ra7de4af31Cond3() {
		__ractx._ra7de4af31Then4()
	}
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Step17() {
	__ractx.v7 = filepath.Join(__ractx.v2, "browser-profile")
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Cond19() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31IfInit20() {
	__ractx.v8 = os.MkdirAll(__ractx.v7, 0o755)
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Then21() {
	{
		__ractx.t0, __ractx.t1 = "", fmt.Errorf("shell: create browser profile directory %s: %w", __ractx.v7, __ractx.v8)
		panic(_ra7de4af31Return)
	}
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31If18() {
	__ractx._ra7de4af31IfInit20()
	if __ractx._ra7de4af31Cond19() {
		__ractx._ra7de4af31Then21()
	}
}
func (__ractx *_ra7de4af31Ctx) execute() {
	__ractx._ra7de4af31Step1()
	__ractx._ra7de4af31If2()
	__ractx._ra7de4af31Step17()
	__ractx._ra7de4af31If18()
	{
		__ractx.t0, __ractx.t1 = __ractx.v7, nil
		panic(_ra7de4af31Return)
	}
}

var _ra7de4af31Return = &struct{}{}

type _ra7de4af31Loop struct {
	id        int
	breakLoop bool
}

func _ra7de4af31RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7de4af31RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7de4af31Return {
		panic(value)
	}
}
func _ra7de4af31RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7de4af31RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7de4af31RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7de4af31Loop)
	if !_ra7de4af31LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7de4af31LoopMatches(signal _ra7de4af31Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7de4af31All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7de4af31Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
