package bash

import "errors"

func _ra9fe2ed85RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9fe2ed85Loop)
	if !_ra9fe2ed85LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9fe2ed85LoopMatches(signal _ra9fe2ed85Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9fe2ed85All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9fe2ed85Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func isStdoutStep(kind stepKind) bool {
	switch kind {
	case stepEcho, stepCat, stepHead, stepWc, stepGrep, stepDiff, stepFind:
		return true
	}
	return false
}
func parseFilter(args []string) (result1 stage, result2 error) {
	__ractx := &_raceec8d5eCtx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raceec8d5eRecoverReturn(value)
	}()
	defer func() {
		_raceec8d5eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raceec8d5eCtx struct {
	v0     []string
	t1     stage
	t2     error
	defers []func()
	t4     string
}

func (__ractx *_raceec8d5eCtx) _raceec8d5eCond2() bool {
	return len(__ractx.v0) == 0
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eThen3() {
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("empty pipe stage")
		panic(_raceec8d5eReturn)
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eIf1() {
	if __ractx._raceec8d5eCond2() {
		__ractx._raceec8d5eThen3()
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase5() bool {
	return __ractx.t4 == "cat"
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCond8() bool {
	return len(__ractx.v0) > 1
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eThen9() {
	{
		__ractx.t1, __ractx.t2 = stage{}, errors.New("pipe stage cat takes no path")
		panic(_raceec8d5eReturn)
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eIf7() {
	if __ractx._raceec8d5eCond8() {
		__ractx._raceec8d5eThen9()
	}
}
