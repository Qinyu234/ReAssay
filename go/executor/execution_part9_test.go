package executor

import "testing"

func (__ractx *_ra7b577479Ctx) _ra7b577479Range7() {
	__ractx._ra7b577479RangeValue8()
	for _, __ractx.v4 = range __ractx.t12 {
		if _ra7b577479RunLoop(1, func() {
			__ractx._ra7b577479Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_ra7b577479Ctx) execute() {
	__ractx._ra7b577479Step1()
	__ractx._ra7b577479Step2()
	__ractx._ra7b577479If3()
	__ractx._ra7b577479Range7()
}

var _ra7b577479Return = &struct{}{}

type _ra7b577479Loop struct {
	id        int
	breakLoop bool
}

func _ra7b577479RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7b577479RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7b577479Return {
		panic(value)
	}
}
func _ra7b577479RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7b577479RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7b577479RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7b577479Loop)
	if !_ra7b577479LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7b577479LoopMatches(signal _ra7b577479Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7b577479All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7b577479Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestToolsCoverAgentCatalog(t *testing.T) {
	__ractx := &_rae5da76cdCtx{v0: t}
	defer func() {
		value := recover()
		_rae5da76cdRecoverReturn(value)
	}()
	defer func() {
		_rae5da76cdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae5da76cdCtx struct {
	v0     *testing.T
	v1     *Executor
	v2     map[string]bool
	v3     Tool
	v4     string
	defers []func()
	t6     []Tool
	t7     []string
}

func (__ractx *_rae5da76cdCtx) _rae5da76cdStep1() {
	__ractx.v1 = &Executor{}
}
