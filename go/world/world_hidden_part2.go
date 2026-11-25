package world

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func _raf4d8b582RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf4d8b582Loop)
	if !_raf4d8b582LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf4d8b582LoopMatches(signal _raf4d8b582Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf4d8b582All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf4d8b582Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (w *World) IsHidden(relative string) bool {
	_, err := os.Lstat(filepath.Join(w.hidden, filepath.FromSlash(relative)))
	return err == nil
}
func (w *World) Hide(relative string) (result1 error) {
	__ractx := &_raa92879a5Ctx{v0: w, v1: relative}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_raa92879a5RecoverReturn(value)
	}()
	defer func() {
		_raa92879a5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa92879a5Ctx struct {
	v0     *World
	v1     string
	t2     error
	v3     string
	v4     error
	v5     string
	v6     error
	v7     []byte
	v8     error
	v9     error
	v10    error
	v11    error
	defers []func()
}

func (__ractx *_raa92879a5Ctx) _raa92879a5Step1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.resolve(__ractx.v1, false)
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Then4() {
	{
		__ractx.t2 = __ractx.v4
		panic(_raa92879a5Return)
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5If2() {
	if __ractx._raa92879a5Cond3() {
		__ractx._raa92879a5Then4()
	}
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Step5() {
	__ractx.v5 = filepath.Join(__ractx.v0.hidden, filepath.FromSlash(__ractx.v1))
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Cond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raa92879a5Ctx) _raa92879a5IfInit8() {
	__ractx.v6 = checkRegular(__ractx.v3)
}
func (__ractx *_raa92879a5Ctx) _raa92879a5Cond11() bool {
	return errors.Is(__ractx.v6, fs.ErrNotExist) && __ractx.v0.IsHidden(__ractx.v1)
}
