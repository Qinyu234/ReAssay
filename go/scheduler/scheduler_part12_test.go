package scheduler

import (
	"errors"
	"time"
)

func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Cond31() bool {
	return !errors.Is(__ractx.v4[__ractx.v6].Err, ErrMaxTasks)
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Step33() {
	__ractx.v0.Fatalf("outcome %d error = %v, want ErrMaxTasks", __ractx.v6, __ractx.v4[__ractx.v6].Err)
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Then32() {
	__ractx._raa0abdcd6Step33()
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6If30() {
	if __ractx._raa0abdcd6Cond31() {
		__ractx._raa0abdcd6Then32()
	}
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Cond35() bool {
	return __ractx.v4[__ractx.v6].Started != (time.Time{})
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Step37() {
	__ractx.v0.Fatalf("rejected outcome %d was started", __ractx.v6)
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Then36() {
	__ractx._raa0abdcd6Step37()
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6If34() {
	if __ractx._raa0abdcd6Cond35() {
		__ractx._raa0abdcd6Then36()
	}
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Loop29() {
	__ractx._raa0abdcd6If30()
	__ractx._raa0abdcd6If34()
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Post38() {
	__ractx.v6++
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6For26() {
	__ractx._raa0abdcd6Init27()
	for __ractx._raa0abdcd6Cond28() {
		if _raa0abdcd6RunLoop(3, func() {
			__ractx._raa0abdcd6Loop29()
		}) {
			return
		}
		__ractx._raa0abdcd6Post38()
	}
}
func (__ractx *_raa0abdcd6Ctx) execute() {
	{
		__ractx.v1 = *new(int32)
	}
	__ractx._raa0abdcd6Step1()
	__ractx._raa0abdcd6For2()
	__ractx._raa0abdcd6Step8()
	__ractx._raa0abdcd6If9()
	__ractx._raa0abdcd6If13()
	__ractx._raa0abdcd6For17()
	__ractx._raa0abdcd6For26()
}

var _raa0abdcd6Return = &struct{}{}

type _raa0abdcd6Loop struct {
	id        int
	breakLoop bool
}

func _raa0abdcd6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa0abdcd6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa0abdcd6Return {
		panic(value)
	}
}
func _raa0abdcd6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa0abdcd6RecoverLoop(id, recover())
	}()
	fn()
	return
}
