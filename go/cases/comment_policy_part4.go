package cases

import "strconv"

func _raa7396654RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa7396654Loop)
	if !_raa7396654LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa7396654LoopMatches(signal _raa7396654Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa7396654All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa7396654Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func hasHanEscape(text string) (result1 bool) {
	__ractx := &_ra8e2c5a4fCtx{v0: text}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra8e2c5a4fRecoverReturn(value)
	}()
	defer func() {
		_ra8e2c5a4fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8e2c5a4fCtx struct {
	v0     string
	t1     bool
	v2     int
	v3     uint64
	v4     error
	defers []func()
}

func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fInit2() {
	__ractx.v2 = 0
}
func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fCond3() bool {
	return __ractx.v2+6 <= len(__ractx.v0)
}
func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fCond6() bool {
	return __ractx.v0[__ractx.v2] != '\\' || __ractx.v0[__ractx.v2+1] != 'u'
}
func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fThen7() {
	panic(_ra8e2c5a4fLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fIf5() {
	if __ractx._ra8e2c5a4fCond6() {
		__ractx._ra8e2c5a4fThen7()
	}
}
func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fStep8() {
	__ractx.v3, __ractx.v4 = strconv.ParseUint(__ractx.v0[__ractx.v2+2:__ractx.v2+6], 16, 16)
}
func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fCond10() bool {
	return __ractx.v4 == nil && isHanRune(rune(__ractx.v3))
}
func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fThen11() {
	{
		__ractx.t1 = true
		panic(_ra8e2c5a4fReturn)
	}
}
func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fIf9() {
	if __ractx._ra8e2c5a4fCond10() {
		__ractx._ra8e2c5a4fThen11()
	}
}
func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fLoop4() {
	__ractx._ra8e2c5a4fIf5()
	__ractx._ra8e2c5a4fStep8()
	__ractx._ra8e2c5a4fIf9()
}
func (__ractx *_ra8e2c5a4fCtx) _ra8e2c5a4fPost12() {
	__ractx.v2++
}
