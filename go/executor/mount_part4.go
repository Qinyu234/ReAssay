package executor

func _ra36797f1fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra36797f1fLoop)
	if !_ra36797f1fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra36797f1fLoopMatches(signal _ra36797f1fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra36797f1fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra36797f1fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validMountName(name string) (result1 bool) {
	__ractx := &_raf509ff27Ctx{v0: name}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf509ff27RecoverReturn(value)
	}()
	defer func() {
		_raf509ff27RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf509ff27Ctx struct {
	v0     string
	t1     bool
	v2     rune
	defers []func()
	t4     string
}

func (__ractx *_raf509ff27Ctx) _raf509ff27Cond2() bool {
	return _raAny(func() bool {
		return __ractx.v0 == ""
	}, func() bool {
		return __ractx.v0 == "."
	}, func() bool {
		return __ractx.v0 == ".."
	})
}
func (__ractx *_raf509ff27Ctx) _raf509ff27Then3() {
	{
		__ractx.t1 = false
		panic(_raf509ff27Return)
	}
}
func (__ractx *_raf509ff27Ctx) _raf509ff27If1() {
	if __ractx._raf509ff27Cond2() {
		__ractx._raf509ff27Then3()
	}
}
func (__ractx *_raf509ff27Ctx) _raf509ff27RangeValue5() {
	__ractx.t4 = __ractx.v0
}
func (__ractx *_raf509ff27Ctx) _raf509ff27Case8() bool {
	return _raf509ff27Any(func() bool {
		return __ractx.v2 >= 'a' && __ractx.v2 <= 'z'
	}, func() bool {
		return __ractx.v2 >= 'A' && __ractx.v2 <= 'Z'
	}, func() bool {
		return __ractx.v2 >= '0' && __ractx.v2 <= '9'
	}, func() bool {
		return __ractx.v2 == '-'
	}, func() bool {
		return __ractx.v2 == '_'
	})
}
func (__ractx *_raf509ff27Ctx) _raf509ff27CaseBody9() {
}
func (__ractx *_raf509ff27Ctx) _raf509ff27SwitchDefault10() {
	{
		__ractx.t1 = false
		panic(_raf509ff27Return)
	}
}
func (__ractx *_raf509ff27Ctx) _raf509ff27Case11() {
	if __ractx._raf509ff27Case8() {
		__ractx._raf509ff27CaseBody9()
		return
	} else {
		__ractx._raf509ff27SwitchDefault10()
	}
}
