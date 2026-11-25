package cases

import (
	"context"
	"errors"
	"fmt"
	"os"
)

func (__ractx *_ra3f451250Ctx) execute() {
	__ractx._ra3f451250Step1()
	__ractx._ra3f451250If2()
	__ractx._ra3f451250Step5()
	__ractx._ra3f451250Step6()
	__ractx._ra3f451250If7()
	{
		deferFn := os.RemoveAll
		var deferArg0 string = __ractx.v10
		__ractx.defers = append(__ractx.defers, func() {
			deferFn(deferArg0)
		})
	}
	__ractx._ra3f451250If10()
	__ractx._ra3f451250If14()
	__ractx._ra3f451250Step18()
	{
		deferFn := __ractx.v13
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra3f451250Step19()
	__ractx._ra3f451250If20()
	__ractx._ra3f451250Step24()
	__ractx._ra3f451250If25()
	__ractx._ra3f451250Step29()
	__ractx._ra3f451250If30()
	{
		__ractx.t3, __ractx.t4 = __ractx.v9(nil)
		panic(_ra3f451250Return)
	}
}

var _ra3f451250Return = &struct{}{}

type _ra3f451250Loop struct {
	id        int
	breakLoop bool
}

func _ra3f451250RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3f451250RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3f451250Return {
		panic(value)
	}
}
func _ra3f451250RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3f451250RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3f451250RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3f451250Loop)
	if !_ra3f451250LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3f451250LoopMatches(signal _ra3f451250Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3f451250All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3f451250Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func commandError(plan Plan, name string, err error, output string) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s: command %s timed out\n%s", plan.ID, name, indent(output))
	}
	return fmt.Errorf("%s: command %s failed: %w\n%s", plan.ID, name, err, indent(output))
}
