package commentlint

func _radb82c5fdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _radb82c5fdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _radb82c5fdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_radb82c5fdLoop)
	if !_radb82c5fdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _radb82c5fdLoopMatches(signal _radb82c5fdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _radb82c5fdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _radb82c5fdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func scanCLike(path string, data []byte) (result1 []Finding) {
	__ractx := &_ra386e0d85Ctx{v0: path, v1: data}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra386e0d85RecoverReturn(value)
	}()
	defer func() {
		_ra386e0d85RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra386e0d85Ctx struct {
	v0     string
	v1     []byte
	t2     []Finding
	v3     []Finding
	v4     int
	v5     int
	v6     int
	defers []func()
}

func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step1() {
	__ractx.v3 = make([]Finding, 0)
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Init3() {
	__ractx.v4 = 0
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Cond4() bool {
	return __ractx.v4 < len(__ractx.v1)
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Case7() bool {
	return __ractx.v1[__ractx.v4] == '\''
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step9() {
	__ractx.v4 = skipQuoted(__ractx.v1, __ractx.v4, '\'')
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85CaseBody8() {
	__ractx._ra386e0d85Step9()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Case10() bool {
	return __ractx.v1[__ractx.v4] == '"'
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step12() {
	__ractx.v4 = skipQuoted(__ractx.v1, __ractx.v4, '"')
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85CaseBody11() {
	__ractx._ra386e0d85Step12()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Case13() bool {
	return _raAll(func() bool {
		return __ractx.v1[__ractx.v4] == '/'
	}, func() bool {
		return __ractx.v4+1 < len(__ractx.v1)
	}, func() bool {
		return __ractx.v1[__ractx.v4+1] == '/'
	})
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step15() {
	__ractx.v5 = __ractx.v4
}
