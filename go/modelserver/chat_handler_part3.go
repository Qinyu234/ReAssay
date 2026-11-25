package modelserver

func (__ractx *_ra9ddde6dcCtx) execute() {
	__ractx._ra9ddde6dcIf1()
	__ractx._ra9ddde6dcIf5()
	{
		__ractx.v3 = *new(ChatRequest)
	}
	__ractx._ra9ddde6dcIf9()
	__ractx._ra9ddde6dcIf14()
	__ractx._ra9ddde6dcIf19()
	__ractx._ra9ddde6dcIf24()
	__ractx._ra9ddde6dcIf29()
	__ractx._ra9ddde6dcStep34()
}

var _ra9ddde6dcReturn = &struct{}{}

type _ra9ddde6dcLoop struct {
	id        int
	breakLoop bool
}

func _ra9ddde6dcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9ddde6dcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9ddde6dcReturn {
		panic(value)
	}
}
func _ra9ddde6dcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9ddde6dcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9ddde6dcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9ddde6dcLoop)
	if !_ra9ddde6dcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9ddde6dcLoopMatches(signal _ra9ddde6dcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9ddde6dcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9ddde6dcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func validateChatIdentity(req *ChatRequest) (result1 error) {
	__ractx := &_ra88600ba5Ctx{v0: req}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra88600ba5RecoverReturn(value)
	}()
	defer func() {
		_ra88600ba5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra88600ba5Ctx struct {
	v0     *ChatRequest
	t1     error
	defers []func()
}

func (__ractx *_ra88600ba5Ctx) _ra88600ba5Cond2() bool {
	return __ractx.v0.ID == ""
}
func (__ractx *_ra88600ba5Ctx) _ra88600ba5Then3() {
	{
		__ractx.t1 = fail(errInvalid, "id is required as the idempotency key")
		panic(_ra88600ba5Return)
	}
}
