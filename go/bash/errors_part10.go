package bash

func _rab9ee6c54RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab9ee6c54Loop)
	if !_rab9ee6c54LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab9ee6c54LoopMatches(signal _rab9ee6c54Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab9ee6c54All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab9ee6c54Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func lowerASCII(c byte) byte {
	if c >= 'A' && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}
func isHostPathByte(c byte) (result1 bool) {
	__ractx := &_ra435c110dCtx{v0: c}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra435c110dRecoverReturn(value)
	}()
	defer func() {
		_ra435c110dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra435c110dCtx struct {
	v0     byte
	t1     bool
	defers []func()
	t3     byte
}

func (__ractx *_ra435c110dCtx) _ra435c110dCase2() bool {
	return _ra435c110dAny(func() bool {
		return __ractx.v0 >= 'a' && __ractx.v0 <= 'z'
	}, func() bool {
		return __ractx.v0 >= 'A' && __ractx.v0 <= 'Z'
	}, func() bool {
		return __ractx.v0 >= '0' && __ractx.v0 <= '9'
	})
}
func (__ractx *_ra435c110dCtx) _ra435c110dCaseBody3() {
	{
		__ractx.t1 = true
		panic(_ra435c110dReturn)
	}
}
func (__ractx *_ra435c110dCtx) _ra435c110dCase4() bool {
	return __ractx.v0 >= 0x80
}
func (__ractx *_ra435c110dCtx) _ra435c110dCaseBody5() {
	{
		__ractx.t1 = true
		panic(_ra435c110dReturn)
	}
}
func (__ractx *_ra435c110dCtx) _ra435c110dSwitchEnd6() {
}
func (__ractx *_ra435c110dCtx) _ra435c110dCase7() {
	if __ractx._ra435c110dCase4() {
		__ractx._ra435c110dCaseBody5()
		return
	} else {
		__ractx._ra435c110dSwitchEnd6()
	}
}
