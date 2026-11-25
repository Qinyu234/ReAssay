package bash

import (
	"fmt"
	"reassay/world"
	"strings"
)

func (__ractx *_raf8168132Ctx) _raf8168132Loop3() {
	__ractx._raf8168132Step4()
	__ractx._raf8168132If5()
	__ractx._raf8168132Step8()
	__ractx._raf8168132If9()
	__ractx._raf8168132Step12()
	__ractx._raf8168132If13()
	__ractx._raf8168132Range16()
}
func (__ractx *_raf8168132Ctx) _raf8168132Range1() {
	__ractx._raf8168132RangeValue2()
	for _, __ractx.v6 = range __ractx.t15 {
		if _raf8168132RunLoop(1, func() {
			__ractx._raf8168132Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_raf8168132Ctx) execute() {
	{
		__ractx.v5 = *new([]world.Pair)
	}
	__ractx._raf8168132Range1()
	{
		__ractx.t3, __ractx.t4 = __ractx.v5, nil
		panic(_raf8168132Return)
	}
}

var _raf8168132Return = &struct{}{}

type _raf8168132Loop struct {
	id        int
	breakLoop bool
}

func _raf8168132RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf8168132RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf8168132Return {
		panic(value)
	}
}
func _raf8168132RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf8168132RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf8168132RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf8168132Loop)
	if !_raf8168132LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf8168132LoopMatches(signal _raf8168132Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf8168132All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf8168132Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func catStep(w *world.World, paths []string) (string, []world.Pair, error) {
	var b strings.Builder
	for _, path := range paths {
		bytes, err := w.ReadBytes(path)
		if err != nil {
			return "", nil, fmt.Errorf("cat: %s: %w", path, err)
		}
		b.Write(bytes)
	}
	return b.String(), nil, nil
}
