package auth

func (__ractx *_ra3980ddedCtx) execute() {
	__ractx._ra3980ddedIf1()
	__ractx._ra3980ddedIf4()
	__ractx._ra3980ddedRange7()
	__ractx._ra3980ddedRange14()
	__ractx._ra3980ddedRange21()
	{
		__ractx.t1, __ractx.t2 = Rights{read: cloneStrings(__ractx.v0.Read),
			write: cloneStrings(__ractx.v0.Write), exec: cloneStrings(__ractx.v0.Exec),
			net: __ractx.v0.Net, maxBytes: __ractx.v0.MaxBytes, maxAtoms: __ractx.v0.MaxAtoms}, nil
		panic(_ra3980ddedReturn)
	}
}

var _ra3980ddedReturn = &struct{}{}

type _ra3980ddedLoop struct {
	id        int
	breakLoop bool
}

func _ra3980ddedRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3980ddedRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3980ddedReturn {
		panic(value)
	}
}
func _ra3980ddedRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3980ddedRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3980ddedRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3980ddedLoop)
	if !_ra3980ddedLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3980ddedLoopMatches(signal _ra3980ddedLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3980ddedAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3980ddedAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
