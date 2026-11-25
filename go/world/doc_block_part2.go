package world

func (__ractx *_racb05120fCtx) execute() {
	__ractx._racb05120fStep1()
	__ractx._racb05120fIf2()
	__ractx._racb05120fStep5()
	__ractx._racb05120fIf6()
	__ractx._racb05120fStep9()
	__ractx._racb05120fIf10()
	{
		__ractx.t4, __ractx.t5 = __ractx.v9.Render(), nil
		panic(_racb05120fReturn)
	}
}

var _racb05120fReturn = &struct{}{}

type _racb05120fLoop struct {
	id        int
	breakLoop bool
}

func _racb05120fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racb05120fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racb05120fReturn {
		panic(value)
	}
}
func _racb05120fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racb05120fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racb05120fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racb05120fLoop)
	if !_racb05120fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racb05120fLoopMatches(signal _racb05120fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racb05120fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racb05120fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func InsertLines(prior []byte, after uint64, insertion []byte) (result1 []byte, result2 error) {
	__ractx := &_rac9d9e6e4Ctx{v0: prior, v1: after, v2: insertion}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_rac9d9e6e4RecoverReturn(value)
	}()
	defer func() {
		_rac9d9e6e4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac9d9e6e4Ctx struct {
	v0     []byte
	v1     uint64
	v2     []byte
	t3     []byte
	t4     error
	v5     Doc
	v6     error
	v7     []string
	v8     Doc
	defers []func()
}

func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4Step1() {
	__ractx.v5, __ractx.v6 = ParseDoc(__ractx.v0)
}
