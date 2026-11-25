package bash

func (__ractx *_rad3f0aaf9Ctx) execute() {
	__ractx._rad3f0aaf9Step1()
	__ractx._rad3f0aaf9If2()
	__ractx._rad3f0aaf9Step7()
	{
		__ractx.v5 = *new([]hostRootPattern)
	}
	__ractx._rad3f0aaf9Step8()
	__ractx._rad3f0aaf9Range9()
	__ractx._rad3f0aaf9Step21()
	{
		__ractx.t1 = __ractx.v5
		panic(_rad3f0aaf9Return)
	}
}

var _rad3f0aaf9Return = &struct{}{}

type _rad3f0aaf9Loop struct {
	id        int
	breakLoop bool
}

func _rad3f0aaf9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad3f0aaf9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad3f0aaf9Return {
		panic(value)
	}
}
func _rad3f0aaf9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad3f0aaf9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad3f0aaf9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad3f0aaf9Loop)
	if !_rad3f0aaf9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad3f0aaf9LoopMatches(signal _rad3f0aaf9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad3f0aaf9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad3f0aaf9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func matchHostRoot(text string, patterns []hostRootPattern) (hostRootPattern, bool) {
	for _, pattern := range patterns {
		if hasFoldPrefix(text, pattern.text) {
			return pattern, true
		}
	}
	return hostRootPattern{}, false
}
func hasFoldPrefix(text, prefix string) (result1 bool) {
	__ractx := &_rab9ee6c54Ctx{v0: text, v1: prefix}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rab9ee6c54RecoverReturn(value)
	}()
	defer func() {
		_rab9ee6c54RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab9ee6c54Ctx struct {
	v0     string
	v1     string
	t2     bool
	v3     int
	defers []func()
}
