package llm

import (
	"fmt"
	"strings"
)

func (__ractx *_ra4d4eb865Ctx) _ra4d4eb865IfInit3() {
	__ractx.v3, __ractx.v4 = Vendors[__ractx.v0]
}
func (__ractx *_ra4d4eb865Ctx) _ra4d4eb865Then4() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra4d4eb865Return)
	}
}
func (__ractx *_ra4d4eb865Ctx) _ra4d4eb865If1() {
	__ractx._ra4d4eb865IfInit3()
	if __ractx._ra4d4eb865Cond2() {
		__ractx._ra4d4eb865Then4()
	}
}
func (__ractx *_ra4d4eb865Ctx) _ra4d4eb865Cond6() bool {
	return strings.HasPrefix(__ractx.v0, "http://") || strings.HasPrefix(__ractx.v0, "https://")
}
func (__ractx *_ra4d4eb865Ctx) _ra4d4eb865Then7() {
	{
		__ractx.t1, __ractx.t2 = Vendor{BaseURL: __ractx.v0, Wire: OpenAIChat, Auth: authBearer, Env: "LLM_API_KEY"}, nil
		panic(_ra4d4eb865Return)
	}
}
func (__ractx *_ra4d4eb865Ctx) _ra4d4eb865If5() {
	if __ractx._ra4d4eb865Cond6() {
		__ractx._ra4d4eb865Then7()
	}
}
func (__ractx *_ra4d4eb865Ctx) execute() {
	__ractx._ra4d4eb865If1()
	__ractx._ra4d4eb865If5()
	{
		__ractx.t1, __ractx.t2 = Vendor{},
			fmt.Errorf("unknown vendor %q: either add it to Vendors or pass an http(s) URL directly", __ractx.v0)
		panic(_ra4d4eb865Return)
	}
}

var _ra4d4eb865Return = &struct{}{}

type _ra4d4eb865Loop struct {
	id        int
	breakLoop bool
}

func _ra4d4eb865RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4d4eb865RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4d4eb865Return {
		panic(value)
	}
}
func _ra4d4eb865RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4d4eb865RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4d4eb865RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4d4eb865Loop)
	if !_ra4d4eb865LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4d4eb865LoopMatches(signal _ra4d4eb865Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4d4eb865All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4d4eb865Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
