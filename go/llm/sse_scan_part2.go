package llm

func (__ractx *_rac9e8c077Ctx) execute() {
	__ractx._rac9e8c077If1()
	__ractx._rac9e8c077If13()
	{
		__ractx.v2, __ractx.v3, __ractx.v4 = 0, nil, nil
		panic(_rac9e8c077Return)
	}
}

var _rac9e8c077Return = &struct{}{}

type _rac9e8c077Loop struct {
	id        int
	breakLoop bool
}

func _rac9e8c077RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac9e8c077RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac9e8c077Return {
		panic(value)
	}
}
func _rac9e8c077RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac9e8c077RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac9e8c077RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac9e8c077Loop)
	if !_rac9e8c077LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac9e8c077LoopMatches(signal _rac9e8c077Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac9e8c077All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac9e8c077Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
