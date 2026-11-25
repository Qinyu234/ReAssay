package executor

import (
	"fmt"
	"os/user"
	"reassay/bash"
)

func (__ractx *_raddd55fb6Ctx) _raddd55fb6Then19() {
	{
		__ractx.t3, __ractx.t4 = bash.Mount{},
			fmt.Errorf("-project %q is invalid: only letters, digits, - and _ are al"+
				"lowed; it must not be empty, . or ..", __ractx.v1)
		panic(_raddd55fb6Return)
	}
}
func (__ractx *_raddd55fb6Ctx) _raddd55fb6If17() {
	if __ractx._raddd55fb6Cond18() {
		__ractx._raddd55fb6Then19()
	}
}
func (__ractx *_raddd55fb6Ctx) execute() {
	__ractx._raddd55fb6If1()
	__ractx._raddd55fb6If5()
	__ractx._raddd55fb6If14()
	__ractx._raddd55fb6If17()
	{
		__ractx.t3, __ractx.t4 = bash.Mount{Owner: __ractx.v0, Project: __ractx.v1}, nil
		panic(_raddd55fb6Return)
	}
}

var _raddd55fb6Return = &struct{}{}

type _raddd55fb6Loop struct {
	id        int
	breakLoop bool
}

func _raddd55fb6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raddd55fb6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raddd55fb6Return {
		panic(value)
	}
}
func _raddd55fb6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raddd55fb6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raddd55fb6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raddd55fb6Loop)
	if !_raddd55fb6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raddd55fb6LoopMatches(signal _raddd55fb6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raddd55fb6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raddd55fb6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func defaultOwner() (result1 string) {
	__ractx := &_ra36797f1fCtx{}
	defer func() {
		value := recover()
		result1 = __ractx.t0
		_ra36797f1fRecoverReturn(value)
	}()
	defer func() {
		_ra36797f1fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra36797f1fCtx struct {
	t0     string
	v1     *user.User
	v2     error
	v3     string
	v4     int
	defers []func()
}
