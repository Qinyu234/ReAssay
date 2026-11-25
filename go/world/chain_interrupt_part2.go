package world

import "os"

func (__ractx *_ra9c7bd216Ctx) execute() {
	__ractx._ra9c7bd216Step1()
	__ractx._ra9c7bd216If2()
	__ractx._ra9c7bd216Step5()
	__ractx._ra9c7bd216If6()
	{
		deferFn := __ractx.v5.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra9c7bd216If9()
	{
		__ractx.t2 = __ractx.v5.Sync()
		panic(_ra9c7bd216Return)
	}
}

var _ra9c7bd216Return = &struct{}{}

type _ra9c7bd216Loop struct {
	id        int
	breakLoop bool
}

func _ra9c7bd216RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9c7bd216RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9c7bd216Return {
		panic(value)
	}
}
func _ra9c7bd216RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9c7bd216RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9c7bd216RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9c7bd216Loop)
	if !_ra9c7bd216LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9c7bd216LoopMatches(signal _ra9c7bd216Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9c7bd216All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9c7bd216Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (c *Chain) End() error {
	if err := os.Remove(c.pendingPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
func (c *Chain) Interrupted() (result1 Interrupt, result2 bool, result3 error) {
	__ractx := &_ra150543aeCtx{v0: c}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		result3 = __ractx.t3
		_ra150543aeRecoverReturn(value)
	}()
	defer func() {
		_ra150543aeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
