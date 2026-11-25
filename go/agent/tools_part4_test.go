package agent

import (
	"encoding/json"
	"reassay/llm"
	"testing"
)

func (__ractx *_ra7a70895eCtx) _ra7a70895eIf13() {
	if __ractx._ra7a70895eCond14() {
		__ractx._ra7a70895eThen15()
	}
}
func (__ractx *_ra7a70895eCtx) execute() {
	__ractx._ra7a70895eStep1()
	__ractx._ra7a70895eRange2()
	__ractx._ra7a70895eRange6()
	__ractx._ra7a70895eIf13()
}

var _ra7a70895eReturn = &struct{}{}

type _ra7a70895eLoop struct {
	id        int
	breakLoop bool
}

func _ra7a70895eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7a70895eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7a70895eReturn {
		panic(value)
	}
}
func _ra7a70895eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7a70895eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7a70895eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7a70895eLoop)
	if !_ra7a70895eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7a70895eLoopMatches(signal _ra7a70895eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7a70895eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7a70895eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestToolSchemasAreJSONObjects(t *testing.T) {
	__ractx := &_ra2e8af91dCtx{v0: t}
	defer func() {
		value := recover()
		_ra2e8af91dRecoverReturn(value)
	}()
	defer func() {
		_ra2e8af91dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2e8af91dCtx struct {
	v0     *testing.T
	v1     llm.Tool
	v2     map[string]any
	v3     error
	defers []func()
	t5     []llm.Tool
}

func (__ractx *_ra2e8af91dCtx) _ra2e8af91dRangeValue2() {
	__ractx.t5 = Tools()
}
func (__ractx *_ra2e8af91dCtx) _ra2e8af91dCond5() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2e8af91dCtx) _ra2e8af91dIfInit6() {
	__ractx.v3 = json.Unmarshal(__ractx.v1.Parameters, &__ractx.v2)
}
