package modelserver

func (__ractx *_rac8b04ce5Ctx) _rac8b04ce5Range4() {
	__ractx._rac8b04ce5RangeValue5()
	for _, __ractx.v2 = range __ractx.t4 {
		if _rac8b04ce5RunLoop(1, func() {
			__ractx._rac8b04ce5Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_rac8b04ce5Ctx) execute() {
	__ractx._rac8b04ce5If1()
	__ractx._rac8b04ce5Range4()
	{
		__ractx.t1 = true
		panic(_rac8b04ce5Return)
	}
}

var _rac8b04ce5Return = &struct{}{}

type _rac8b04ce5Loop struct {
	id        int
	breakLoop bool
}

func _rac8b04ce5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac8b04ce5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac8b04ce5Return {
		panic(value)
	}
}
func _rac8b04ce5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac8b04ce5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac8b04ce5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac8b04ce5Loop)
	if !_rac8b04ce5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac8b04ce5LoopMatches(signal _rac8b04ce5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac8b04ce5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac8b04ce5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func lowerHex(r rune) (result1 bool) {
	__ractx := &_ra8dfaf21eCtx{v0: r}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra8dfaf21eRecoverReturn(value)
	}()
	defer func() {
		_ra8dfaf21eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8dfaf21eCtx struct {
	v0     rune
	t1     bool
	defers []func()
}
