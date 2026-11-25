package bash

import "reassay/world"

func _rab45e3b99RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab45e3b99Loop)
	if !_rab45e3b99LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab45e3b99LoopMatches(signal _rab45e3b99Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab45e3b99All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab45e3b99Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func dockerEffect(before, after resourceState) (result1 world.Effect) {
	__ractx := &_ra5b7aabf4Ctx{v0: before, v1: after}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra5b7aabf4RecoverReturn(value)
	}()
	defer func() {
		_ra5b7aabf4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5b7aabf4Ctx struct {
	v0     resourceState
	v1     resourceState
	t2     world.Effect
	v3     []string
	v4     []string
	v5     []string
	v6     string
	v7     string
	v8     string
	v9     []string
	v10    string
	defers []func()
	t12    []string
	t13    []string
}

func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Step1() {
	__ractx.v3 = addedIDs(__ractx.v0.images, __ractx.v1.images)
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Step2() {
	__ractx.v4 = addedIDs(__ractx.v0.containers, __ractx.v1.containers)
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4RangeValue4() {
	__ractx.t12 = __ractx.v4
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Step6() {
	__ractx.v5 = append(__ractx.v5, "docker rm -f "+__ractx.v6)
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Loop5() {
	__ractx._ra5b7aabf4Step6()
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Range3() {
	__ractx._ra5b7aabf4RangeValue4()
	for _, __ractx.v6 = range __ractx.t12 {
		if _ra5b7aabf4RunLoop(1, func() {
			__ractx._ra5b7aabf4Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4RangeValue8() {
	__ractx.t13 = __ractx.v3
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Step10() {
	__ractx.v5 = append(__ractx.v5, "docker image rm "+__ractx.v7)
}
func (__ractx *_ra5b7aabf4Ctx) _ra5b7aabf4Loop9() {
	__ractx._ra5b7aabf4Step10()
}
