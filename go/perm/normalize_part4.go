package perm

func (__ractx *_rabd7b0036Ctx) _rabd7b0036If14() {
	if __ractx._rabd7b0036Cond15() {
		__ractx._rabd7b0036Then16()
	}
}
func (__ractx *_rabd7b0036Ctx) execute() {
	__ractx._rabd7b0036Step1()
	__ractx._rabd7b0036If2()
	__ractx._rabd7b0036Step5()
	__ractx._rabd7b0036If6()
	__ractx._rabd7b0036Step9()
	__ractx._rabd7b0036If10()
	__ractx._rabd7b0036Step13()
	__ractx._rabd7b0036If14()
	{
		__ractx.t1, __ractx.t2 = Scope{WorkspaceID: __ractx.v3,
			PathPrefix: __ractx.v7, SessionID: __ractx.v5, ConfigurationID: __ractx.v6}, nil
		panic(_rabd7b0036Return)
	}
}

var _rabd7b0036Return = &struct{}{}

type _rabd7b0036Loop struct {
	id        int
	breakLoop bool
}

func _rabd7b0036RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabd7b0036RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabd7b0036Return {
		panic(value)
	}
}
func _rabd7b0036RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabd7b0036RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabd7b0036RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabd7b0036Loop)
	if !_rabd7b0036LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabd7b0036LoopMatches(signal _rabd7b0036Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabd7b0036All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabd7b0036Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func normalizeID(label, value string) (result1 string, result2 error) {
	__ractx := &_ra5b3549cbCtx{v0: label, v1: value}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra5b3549cbRecoverReturn(value)
	}()
	defer func() {
		_ra5b3549cbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5b3549cbCtx struct {
	v0     string
	v1     string
	t2     string
	t3     error
	defers []func()
}
