package bash

import "strings"

func _ra5b7aabf4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5b7aabf4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5b7aabf4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5b7aabf4Loop)
	if !_ra5b7aabf4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5b7aabf4LoopMatches(signal _ra5b7aabf4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5b7aabf4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5b7aabf4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func addedIDs(before, after string) (result1 []string) {
	__ractx := &_ra2c61a3e6Ctx{v0: before, v1: after}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra2c61a3e6RecoverReturn(value)
	}()
	defer func() {
		_ra2c61a3e6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2c61a3e6Ctx struct {
	v0     string
	v1     string
	t2     []string
	v3     map[string]bool
	v4     string
	v5     []string
	v6     []string
	v7     string
	v8     []string
	defers []func()
	t10    []string
	t11    []string
}

func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Step1() {
	__ractx.v3 = make(map[string]bool)
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6RangeValue3() {
	__ractx.t10 = strings.Split(__ractx.v0, "\n")
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Step5() {
	__ractx.v5 = strings.Fields(__ractx.v4)
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Cond7() bool {
	return len(__ractx.v5) > 0
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Step9() {
	__ractx.v3[__ractx.v5[0]] = true
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Then8() {
	__ractx._ra2c61a3e6Step9()
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6If6() {
	if __ractx._ra2c61a3e6Cond7() {
		__ractx._ra2c61a3e6Then8()
	}
}
func (__ractx *_ra2c61a3e6Ctx) _ra2c61a3e6Loop4() {
	__ractx._ra2c61a3e6Step5()
	__ractx._ra2c61a3e6If6()
}
