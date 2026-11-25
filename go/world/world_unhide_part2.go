package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func (__ractx *_rad2817d24Ctx) _rad2817d24Then9() {
	__ractx._rad2817d24If10()
	__ractx._rad2817d24If13()
	{
		__ractx.t2 = os.Remove(__ractx.v5)
		panic(_rad2817d24Return)
	}
}
func (__ractx *_rad2817d24Ctx) _rad2817d24If6() {
	__ractx._rad2817d24IfInit8()
	if __ractx._rad2817d24Cond7() {
		__ractx._rad2817d24Then9()
	}
}
func (__ractx *_rad2817d24Ctx) execute() {
	{
		deferFn := __ractx.v0.invalidateNames
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rad2817d24Step1()
	__ractx._rad2817d24If2()
	__ractx._rad2817d24Step5()
	__ractx._rad2817d24If6()
	{
		__ractx.t2 = nil
		panic(_rad2817d24Return)
	}
}

var _rad2817d24Return = &struct{}{}

type _rad2817d24Loop struct {
	id        int
	breakLoop bool
}

func _rad2817d24RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad2817d24RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad2817d24Return {
		panic(value)
	}
}
func _rad2817d24RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad2817d24RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad2817d24RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad2817d24Loop)
	if !_rad2817d24LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad2817d24LoopMatches(signal _rad2817d24Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad2817d24All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad2817d24Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (w *World) clearHiddenMarker(relative string) error {
	err := os.Remove(filepath.Join(w.hidden, filepath.FromSlash(relative)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
