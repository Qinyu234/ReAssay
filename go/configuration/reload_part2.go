package configuration

func (__ractx *_ra9f238ebbCtx) _ra9f238ebbThen17() {
	{
		__ractx.t1 = __ractx.v3
		panic(_ra9f238ebbReturn)
	}
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbIf15() {
	if __ractx._ra9f238ebbCond16() {
		__ractx._ra9f238ebbThen17()
	}
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbStep18() {
	__ractx.v0.configurations = __ractx.v4
}
func (__ractx *_ra9f238ebbCtx) execute() {
	__ractx._ra9f238ebbStep1()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra9f238ebbStep2()
	__ractx._ra9f238ebbIf3()
	__ractx._ra9f238ebbIf7()
	__ractx._ra9f238ebbIf10()
	__ractx._ra9f238ebbStep14()
	__ractx._ra9f238ebbIf15()
	__ractx._ra9f238ebbStep18()
	{
		__ractx.t1 = nil
		panic(_ra9f238ebbReturn)
	}
}

var _ra9f238ebbReturn = &struct{}{}

type _ra9f238ebbLoop struct {
	id        int
	breakLoop bool
}

func _ra9f238ebbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9f238ebbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9f238ebbReturn {
		panic(value)
	}
}
func _ra9f238ebbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9f238ebbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9f238ebbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9f238ebbLoop)
	if !_ra9f238ebbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9f238ebbLoopMatches(signal _ra9f238ebbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9f238ebbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9f238ebbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return nil
}
