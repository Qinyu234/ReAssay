package commentlint

func _ra6e5d2142All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6e5d2142Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func scanCSS(path string, data []byte) (result1 []Finding) {
	__ractx := &_rafe7688eeCtx{v0: path, v1: data}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rafe7688eeRecoverReturn(value)
	}()
	defer func() {
		_rafe7688eeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafe7688eeCtx struct {
	v0     string
	v1     []byte
	t2     []Finding
	v3     []Finding
	v4     int
	v5     int
	defers []func()
}

func (__ractx *_rafe7688eeCtx) _rafe7688eeStep1() {
	__ractx.v3 = make([]Finding, 0)
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeInit3() {
	__ractx.v4 = 0
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCond4() bool {
	return __ractx.v4 < len(__ractx.v1)
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCase7() bool {
	return __ractx.v1[__ractx.v4] == '\''
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeStep9() {
	__ractx.v4 = skipQuoted(__ractx.v1, __ractx.v4, '\'')
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCaseBody8() {
	__ractx._rafe7688eeStep9()
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCase10() bool {
	return __ractx.v1[__ractx.v4] == '"'
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeStep12() {
	__ractx.v4 = skipQuoted(__ractx.v1, __ractx.v4, '"')
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCaseBody11() {
	__ractx._rafe7688eeStep12()
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCase13() bool {
	return _raAll(func() bool {
		return __ractx.v1[__ractx.v4] == '/'
	}, func() bool {
		return __ractx.v4+1 < len(__ractx.v1)
	}, func() bool {
		return __ractx.v1[__ractx.v4+1] == '*'
	})
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeStep15() {
	__ractx.v5 = __ractx.v4
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeStep16() {
	__ractx.v4 += 2
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCond18() bool {
	return __ractx.v4+1 < len(__ractx.v1) && !(__ractx.v1[__ractx.v4] == '*' && __ractx.v1[__ractx.v4+1] == '/')
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeStep20() {
	__ractx.v4++
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeLoop19() {
	__ractx._rafe7688eeStep20()
}
