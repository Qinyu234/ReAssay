package modelserver

import "reassay/store"

func _rafdf2adcaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafdf2adcaLoop)
	if !_rafdf2adcaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafdf2adcaLoopMatches(signal _rafdf2adcaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafdf2adcaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafdf2adcaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func sameEvent(left, right store.Event) (result1 bool) {
	__ractx := &_ra36ac8b35Ctx{v0: left, v1: right}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra36ac8b35RecoverReturn(value)
	}()
	defer func() {
		_ra36ac8b35RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra36ac8b35Ctx struct {
	v0     store.Event
	v1     store.Event
	t2     bool
	defers []func()
}

func (__ractx *_ra36ac8b35Ctx) execute() {
	{
		__ractx.t2 = _raAll(func() bool {
			return __ractx.v0.Type == __ractx.v1.Type
		}, func() bool {
			return __ractx.v0.Dir == __ractx.v1.Dir
		}, func() bool {
			return __ractx.v0.Role == __ractx.v1.Role
		}, func() bool {
			return __ractx.v0.Content == __ractx.v1.Content
		}, func() bool {
			return __ractx.v0.ToolCallID == __ractx.v1.ToolCallID
		}, func() bool {
			return __ractx.v0.FsSeq == __ractx.v1.FsSeq
		}, func() bool {
			return __ractx.v0.FsGroup == __ractx.v1.FsGroup
		}, func() bool {
			return __ractx.v0.ContextDigest == __ractx.v1.ContextDigest
		}, func() bool {
			return __ractx.v0.PrefixDigest == __ractx.v1.PrefixDigest
		})
		panic(_ra36ac8b35Return)
	}
}

var _ra36ac8b35Return = &struct{}{}

type _ra36ac8b35Loop struct {
	id        int
	breakLoop bool
}

func _ra36ac8b35RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra36ac8b35RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra36ac8b35Return {
		panic(value)
	}
}
