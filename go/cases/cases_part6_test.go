package cases

func (__ractx *_raf4cee081Ctx) _raf4cee081RangeValue20() {
	__ractx.t13 = map[string]string{"GOPROXY": "off", "GOSUMDB": "off",
		"GOTOOLCHAIN": "local", "CARGO_NET_OFFLINE": "true",
		"PYTHONDONTWRITEBYTECODE": "1", "PYTHONHASHSEED": "0", "TZ": "UTC", "CASE_VALUE": "fixed"}
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Cond23() bool {
	return __ractx.v2[__ractx.v9] != __ractx.v10
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Step25() {
	__ractx.v0.Errorf("%s=%q, want %q", __ractx.v9, __ractx.v2[__ractx.v9], __ractx.v10)
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Then24() {
	__ractx._raf4cee081Step25()
}
func (__ractx *_raf4cee081Ctx) _raf4cee081If22() {
	if __ractx._raf4cee081Cond23() {
		__ractx._raf4cee081Then24()
	}
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Loop21() {
	__ractx._raf4cee081If22()
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Range19() {
	__ractx._raf4cee081RangeValue20()
	for __ractx.v9, __ractx.v10 = range __ractx.t13 {
		if _raf4cee081RunLoop(2, func() {
			__ractx._raf4cee081Loop21()
		}) {
			return
		}
	}
}
func (__ractx *_raf4cee081Ctx) execute() {
	__ractx._raf4cee081Step1()
	__ractx._raf4cee081Step2()
	__ractx._raf4cee081Step3()
	__ractx._raf4cee081Range4()
	__ractx._raf4cee081Range19()
}

var _raf4cee081Return = &struct{}{}

type _raf4cee081Loop struct {
	id        int
	breakLoop bool
}

func _raf4cee081RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf4cee081RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf4cee081Return {
		panic(value)
	}
}
func _raf4cee081RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf4cee081RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf4cee081RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf4cee081Loop)
	if !_raf4cee081LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf4cee081LoopMatches(signal _raf4cee081Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf4cee081All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
