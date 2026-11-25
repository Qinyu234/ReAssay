package desktop

import (
	"errors"
	"fmt"
	"net"
)

func _rab80cbf81RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab80cbf81Return {
		panic(value)
	}
}
func _rab80cbf81RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab80cbf81RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab80cbf81RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab80cbf81Loop)
	if !_rab80cbf81LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab80cbf81LoopMatches(signal _rab80cbf81Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab80cbf81All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab80cbf81Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func listenLoopback(address string) (result1 net.Listener, result2 error) {
	__ractx := &_ra21ef8f00Ctx{v0: address}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra21ef8f00RecoverReturn(value)
	}()
	defer func() {
		_ra21ef8f00RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra21ef8f00Ctx struct {
	v0     string
	t1     net.Listener
	t2     error
	v3     string
	v4     string
	v5     error
	v6     net.IP
	v7     net.Listener
	defers []func()
}

func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Step1() {
	__ractx.v3, __ractx.v4, __ractx.v5 = net.SplitHostPort(__ractx.v0)
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("desktop: invalid address: %w", __ractx.v5)
		panic(_ra21ef8f00Return)
	}
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00If2() {
	if __ractx._ra21ef8f00Cond3() {
		__ractx._ra21ef8f00Then4()
	}
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Cond6() bool {
	return __ractx.v3 == ""
}
func (__ractx *_ra21ef8f00Ctx) _ra21ef8f00Then7() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("desktop: address must use loopback")
		panic(_ra21ef8f00Return)
	}
}
