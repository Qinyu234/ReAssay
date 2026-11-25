package bash

import (
	"errors"
	"strings"
)

func (__ractx *_raf2b2eae1Ctx) execute() {
	{
		__ractx.v2 = *new(strings.Builder)
	}
	__ractx._raf2b2eae1For1()
	{
		__ractx.t1 = __ractx.v2.String()
		panic(_raf2b2eae1Return)
	}
}

var _raf2b2eae1Return = &struct{}{}

type _raf2b2eae1Loop struct {
	id        int
	breakLoop bool
}

func _raf2b2eae1RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf2b2eae1RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf2b2eae1Return {
		panic(value)
	}
}
func _raf2b2eae1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf2b2eae1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf2b2eae1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf2b2eae1Loop)
	if !_raf2b2eae1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf2b2eae1LoopMatches(signal _raf2b2eae1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf2b2eae1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf2b2eae1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseCat(args []string) (*step, error) {
	if len(args) == 0 {
		return nil, errors.New("cat needs at least one path")
	}
	return &step{kind: stepCat, paths: args}, nil
}
func parseLs(args []string) (result1 *step, result2 error) {
	__ractx := &_rad62501a5Ctx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rad62501a5RecoverReturn(value)
	}()
	defer func() {
		_rad62501a5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad62501a5Ctx struct {
	v0     []string
	t1     *step
	t2     error
	v3     string
	v4     bool
	v5     string
	defers []func()
	t7     []string
}
