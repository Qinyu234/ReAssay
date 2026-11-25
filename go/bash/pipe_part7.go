package bash

func _raceec8d5eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raceec8d5eLoop)
	if !_raceec8d5eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raceec8d5eLoopMatches(signal _raceec8d5eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raceec8d5eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raceec8d5eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseGrepFilter(args []string) (result1 stage, result2 error) {
	__ractx := &_ra58cc867aCtx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra58cc867aRecoverReturn(value)
	}()
	defer func() {
		_ra58cc867aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra58cc867aCtx struct {
	v0     []string
	t1     stage
	t2     error
	v3     stage
	v4     int
	v5     string
	v6     rune
	defers []func()
	t8     string
	t9     rune
}

func (__ractx *_ra58cc867aCtx) _ra58cc867aStep1() {
	__ractx.v3 = stage{verb: "grep"}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aStep2() {
	__ractx.v4 = 0
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCond4() bool {
	return __ractx.v4 < len(__ractx.v0)
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aStep6() {
	__ractx.v5 = __ractx.v0[__ractx.v4]
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCond8() bool {
	return len(__ractx.v5) < 2 || __ractx.v5[0] != '-'
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aThen9() {
	panic(_ra58cc867aLoop{id: 1, breakLoop: true})
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aIf7() {
	if __ractx._ra58cc867aCond8() {
		__ractx._ra58cc867aThen9()
	}
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aRangeValue11() {
	__ractx.t8 = __ractx.v5[1:]
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCase14() bool {
	return __ractx.t9 == 'n'
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aStep16() {
	__ractx.v3.grep.lineNumbers = true
}
func (__ractx *_ra58cc867aCtx) _ra58cc867aCaseBody15() {
	__ractx._ra58cc867aStep16()
}
