package persona

import (
	"os"
	"path/filepath"
)

func (__ractx *_ra55f583f8Ctx) execute() {
	__ractx._ra55f583f8Step1()
	__ractx._ra55f583f8Range2()
	__ractx._ra55f583f8Range6()
	__ractx._ra55f583f8Step10()
	__ractx._ra55f583f8If11()
	{
		__ractx.t1 = writeAtomic(__ractx.v0.path, __ractx.v7)
		panic(_ra55f583f8Return)
	}
}

var _ra55f583f8Return = &struct{}{}

type _ra55f583f8Loop struct {
	id        int
	breakLoop bool
}

func _ra55f583f8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra55f583f8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra55f583f8Return {
		panic(value)
	}
}
func _ra55f583f8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra55f583f8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra55f583f8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra55f583f8Loop)
	if !_ra55f583f8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra55f583f8LoopMatches(signal _ra55f583f8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra55f583f8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra55f583f8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func writeAtomic(path string, raw []byte) (result1 error) {
	__ractx := &_ra75d5f01Ctx{v0: path, v1: raw}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra75d5f01RecoverReturn(value)
	}()
	defer func() {
		_ra75d5f01RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra75d5f01Ctx struct {
	v0     string
	v1     []byte
	t2     error
	v3     *os.File
	v4     error
	v5     string
	v6     func()
	v7     error
	v8     error
	v9     error
	v10    error
	v11    error
	defers []func()
}

func (__ractx *_ra75d5f01Ctx) _ra75d5f01Step1() {
	__ractx.v3, __ractx.v4 = os.CreateTemp(filepath.Dir(__ractx.v0), ".personas-*.tmp")
}
