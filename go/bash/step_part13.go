package bash

import "strings"

func _ra68488ef5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra68488ef5Return {
		panic(value)
	}
}
func _ra68488ef5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra68488ef5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra68488ef5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra68488ef5Loop)
	if !_ra68488ef5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra68488ef5LoopMatches(signal _ra68488ef5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra68488ef5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra68488ef5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func unescapeEcho(text string) (result1 string) {
	__ractx := &_raf2b2eae1Ctx{v0: text}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf2b2eae1RecoverReturn(value)
	}()
	defer func() {
		_raf2b2eae1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf2b2eae1Ctx struct {
	v0     string
	t1     string
	v2     strings.Builder
	v3     int
	defers []func()
	t5     byte
}

func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Init2() {
	__ractx.v3 = 0
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Cond3() bool {
	return __ractx.v3 < len(__ractx.v0)
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Cond6() bool {
	return __ractx.v0[__ractx.v3] != '\\' || __ractx.v3+1 >= len(__ractx.v0)
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Step8() {
	__ractx.v2.WriteByte(__ractx.v0[__ractx.v3])
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Then7() {
	__ractx._raf2b2eae1Step8()
	panic(_raf2b2eae1Loop{id: 1, breakLoop: false})
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1If5() {
	if __ractx._raf2b2eae1Cond6() {
		__ractx._raf2b2eae1Then7()
	}
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Step9() {
	__ractx.v3++
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Case11() bool {
	return __ractx.t5 == 'n'
}
