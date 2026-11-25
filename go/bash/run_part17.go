package bash

import (
	"fmt"
	"reassay/world"
	"strings"
)

type _rae5f687b3Ctx struct {
	v0     *world.World
	v1     string
	v2     string
	t3     error
	v4     int
	v5     bool
	v6     error
	defers []func()
}

func (__ractx *_rae5f687b3Ctx) _rae5f687b3Step1() {
	__ractx.v4 = strings.LastIndex(__ractx.v1, "/")
}
func (__ractx *_rae5f687b3Ctx) _rae5f687b3Cond3() bool {
	return __ractx.v4 < 0
}
func (__ractx *_rae5f687b3Ctx) _rae5f687b3Then4() {
	{
		__ractx.t3 = nil
		panic(_rae5f687b3Return)
	}
}
func (__ractx *_rae5f687b3Ctx) _rae5f687b3If2() {
	if __ractx._rae5f687b3Cond3() {
		__ractx._rae5f687b3Then4()
	}
}
func (__ractx *_rae5f687b3Ctx) _rae5f687b3Step5() {
	__ractx.v5, __ractx.v6 = __ractx.v0.IsDir(__ractx.v1[:__ractx.v4])
}
func (__ractx *_rae5f687b3Ctx) _rae5f687b3Cond7() bool {
	return __ractx.v6 != nil || !__ractx.v5
}
func (__ractx *_rae5f687b3Ctx) _rae5f687b3Then8() {
	{
		__ractx.t3 = fmt.Errorf("bash: %s: No such file or directory", __ractx.v2)
		panic(_rae5f687b3Return)
	}
}
func (__ractx *_rae5f687b3Ctx) _rae5f687b3If6() {
	if __ractx._rae5f687b3Cond7() {
		__ractx._rae5f687b3Then8()
	}
}
func (__ractx *_rae5f687b3Ctx) execute() {
	__ractx._rae5f687b3Step1()
	__ractx._rae5f687b3If2()
	__ractx._rae5f687b3Step5()
	__ractx._rae5f687b3If6()
	{
		__ractx.t3 = nil
		panic(_rae5f687b3Return)
	}
}

var _rae5f687b3Return = &struct{}{}

type _rae5f687b3Loop struct {
	id        int
	breakLoop bool
}

func _rae5f687b3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae5f687b3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae5f687b3Return {
		panic(value)
	}
}
func _rae5f687b3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae5f687b3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae5f687b3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae5f687b3Loop)
	if !_rae5f687b3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
