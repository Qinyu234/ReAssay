package scheduler

func (__ractx *_ra8b6b8b66Ctx) execute() {
	__ractx._ra8b6b8b66Step1()
	__ractx._ra8b6b8b66For2()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, __ractx.v4
		panic(_ra8b6b8b66Return)
	}
}

var _ra8b6b8b66Return = &struct{}{}

type _ra8b6b8b66Loop struct {
	id        int
	breakLoop bool
}

func _ra8b6b8b66RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8b6b8b66RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8b6b8b66Return {
		panic(value)
	}
}
func _ra8b6b8b66RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8b6b8b66RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8b6b8b66RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8b6b8b66Loop)
	if !_ra8b6b8b66LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8b6b8b66LoopMatches(signal _ra8b6b8b66Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8b6b8b66All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8b6b8b66Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func conflicts(before, after Task) bool {
	return _raAny(func() bool {
		return overlap(before.WritePaths, after.ReadPaths)
	}, func() bool {
		return overlap(before.WritePaths,
			after.WritePaths)
	}, func() bool {
		return overlap(before.ReadPaths, after.WritePaths)
	})
}
func overlap(left, right []string) (result1 bool) {
	__ractx := &_ra555f4affCtx{v0: left, v1: right}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra555f4affRecoverReturn(value)
	}()
	defer func() {
		_ra555f4affRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra555f4affCtx struct {
	v0     []string
	v1     []string
	t2     bool
	v3     string
	v4     string
	defers []func()
	t6     []string
	t7     []string
}

func (__ractx *_ra555f4affCtx) _ra555f4affRangeValue2() {
	__ractx.t6 = __ractx.v0
}
