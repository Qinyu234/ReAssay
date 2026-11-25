package modelserver

func (__ractx *_ra88600ba5Ctx) _ra88600ba5If1() {
	if __ractx._ra88600ba5Cond2() {
		__ractx._ra88600ba5Then3()
	}
}
func (__ractx *_ra88600ba5Ctx) _ra88600ba5Cond5() bool {
	return __ractx.v0.ContextDigest != "" && !validContextDigest(__ractx.v0.ContextDigest)
}
func (__ractx *_ra88600ba5Ctx) _ra88600ba5Then6() {
	{
		__ractx.t1 = fail(errInvalid, "context_digest must be 64 lowercase hexadecimal characters")
		panic(_ra88600ba5Return)
	}
}
func (__ractx *_ra88600ba5Ctx) _ra88600ba5If4() {
	if __ractx._ra88600ba5Cond5() {
		__ractx._ra88600ba5Then6()
	}
}
func (__ractx *_ra88600ba5Ctx) execute() {
	__ractx._ra88600ba5If1()
	__ractx._ra88600ba5If4()
	{
		__ractx.t1 = nil
		panic(_ra88600ba5Return)
	}
}

var _ra88600ba5Return = &struct{}{}

type _ra88600ba5Loop struct {
	id        int
	breakLoop bool
}

func _ra88600ba5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra88600ba5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra88600ba5Return {
		panic(value)
	}
}
func _ra88600ba5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra88600ba5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra88600ba5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra88600ba5Loop)
	if !_ra88600ba5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra88600ba5LoopMatches(signal _ra88600ba5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra88600ba5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra88600ba5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validateChatRequest(req *ChatRequest) (result1 error) {
	__ractx := &_raf1a530daCtx{v0: req}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf1a530daRecoverReturn(value)
	}()
	defer func() {
		_raf1a530daRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
