package bash

import "errors"

func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fPost34() {
	__ractx.v6++
}
func (__ractx *_ra2a16ff5fCtx) _ra2a16ff5fFor4() {
	__ractx._ra2a16ff5fInit5()
	for __ractx._ra2a16ff5fCond6() {
		if _ra2a16ff5fRunLoop(1, func() {
			__ractx._ra2a16ff5fLoop7()
		}) {
			return
		}
		__ractx._ra2a16ff5fPost34()
	}
}
func (__ractx *_ra2a16ff5fCtx) execute() {
	__ractx._ra2a16ff5fStep1()
	__ractx._ra2a16ff5fStep2()
	__ractx._ra2a16ff5fStep3()
	__ractx._ra2a16ff5fFor4()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra2a16ff5fReturn)
	}
}

var _ra2a16ff5fReturn = &struct{}{}

type _ra2a16ff5fLoop struct {
	id        int
	breakLoop bool
}

func _ra2a16ff5fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2a16ff5fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2a16ff5fReturn {
		panic(value)
	}
}
func _ra2a16ff5fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2a16ff5fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2a16ff5fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2a16ff5fLoop)
	if !_ra2a16ff5fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2a16ff5fLoopMatches(signal _ra2a16ff5fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2a16ff5fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2a16ff5fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseDiff(args []string) (*step, error) {
	src, dst, err := twoArgs(args, "diff needs src dst")
	if err != nil {
		return nil, err
	}
	return &step{kind: stepDiff, src: src, dst: dst}, nil
}
func parsePwd(args []string) (*step, error) {
	if len(args) > 0 {
		return nil, errors.New("pwd takes no arguments")
	}
	return &step{kind: stepPwd}, nil
}
