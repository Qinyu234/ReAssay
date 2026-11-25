package kernel

func (__ractx *_raa85db9c7Ctx) execute() {
	__ractx._raa85db9c7Step1()
	__ractx._raa85db9c7If2()
	__ractx._raa85db9c7If5()
	__ractx._raa85db9c7If9()
	{
		__ractx.t5, __ractx.t6 = Receipt{Seq: __ractx.v8.Seq,
			Hash: __ractx.v8.Hash, Stamp: __ractx.v8.Stamp,
			Changed: __ractx.v8.Paths(), TraceID: __ractx.v8.TraceID, SpanID: __ractx.v8.SpanID}, nil
		panic(_raa85db9c7Return)
	}
}

var _raa85db9c7Return = &struct{}{}

type _raa85db9c7Loop struct {
	id        int
	breakLoop bool
}

func _raa85db9c7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa85db9c7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa85db9c7Return {
		panic(value)
	}
}
func _raa85db9c7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa85db9c7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa85db9c7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa85db9c7Loop)
	if !_raa85db9c7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa85db9c7LoopMatches(signal _raa85db9c7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa85db9c7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa85db9c7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
