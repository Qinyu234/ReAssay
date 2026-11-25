package store

func (__ractx *_ra6d9fe11aCtx) execute() {
	__ractx._ra6d9fe11aStep1()
	__ractx._ra6d9fe11aIf2()
	{
		deferFn := __ractx.v3.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	{
		__ractx.v5 = *new([]*Session)
	}
	__ractx._ra6d9fe11aFor5()
	__ractx._ra6d9fe11aIf13()
	__ractx._ra6d9fe11aRange17()
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, nil
		panic(_ra6d9fe11aReturn)
	}
}

var _ra6d9fe11aReturn = &struct{}{}

type _ra6d9fe11aLoop struct {
	id        int
	breakLoop bool
}

func _ra6d9fe11aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6d9fe11aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6d9fe11aReturn {
		panic(value)
	}
}
func _ra6d9fe11aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6d9fe11aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6d9fe11aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6d9fe11aLoop)
	if !_ra6d9fe11aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6d9fe11aLoopMatches(signal _ra6d9fe11aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6d9fe11aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6d9fe11aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Store) Search(query string, limit int) (result1 []*Session, result2 error) {
	__ractx := &_raf34a452cCtx{v0: s, v1: query, v2: limit}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_raf34a452cRecoverReturn(value)
	}()
	defer func() {
		_raf34a452cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
