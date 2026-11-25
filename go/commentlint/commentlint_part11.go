package commentlint

func _ra5a306602LoopMatches(signal _ra5a306602Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5a306602All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5a306602Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func scanJS(path string, data []byte) (result1 []Finding) {
	__ractx := &_radb82c5fdCtx{v0: path, v1: data}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_radb82c5fdRecoverReturn(value)
	}()
	defer func() {
		_radb82c5fdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _radb82c5fdCtx struct {
	v0     string
	v1     []byte
	t2     []Finding
	v3     []Finding
	v4     int
	v5     int
	v6     int
	defers []func()
}

func (__ractx *_radb82c5fdCtx) _radb82c5fdStep1() {
	__ractx.v3 = make([]Finding, 0)
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdInit3() {
	__ractx.v4 = 0
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCond4() bool {
	return __ractx.v4 < len(__ractx.v1)
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCase7() bool {
	return __ractx.v1[__ractx.v4] == '\''
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep9() {
	__ractx.v4 = skipQuoted(__ractx.v1, __ractx.v4, '\'')
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCaseBody8() {
	__ractx._radb82c5fdStep9()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCase10() bool {
	return __ractx.v1[__ractx.v4] == '"'
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep12() {
	__ractx.v4 = skipQuoted(__ractx.v1, __ractx.v4, '"')
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCaseBody11() {
	__ractx._radb82c5fdStep12()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCase13() bool {
	return __ractx.v1[__ractx.v4] == '`'
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep15() {
	__ractx.v4 = skipQuoted(__ractx.v1, __ractx.v4, '`')
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCaseBody14() {
	__ractx._radb82c5fdStep15()
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdCase16() bool {
	return _raAll(func() bool {
		return __ractx.v1[__ractx.v4] == '/'
	}, func() bool {
		return __ractx.v4+1 < len(__ractx.v1)
	}, func() bool {
		return __ractx.v1[__ractx.v4+1] == '/'
	})
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep18() {
	__ractx.v5 = __ractx.v4
}
func (__ractx *_radb82c5fdCtx) _radb82c5fdStep19() {
	__ractx.v4 += 2
}
