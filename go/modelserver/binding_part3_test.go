package modelserver_test

import "testing"

func (__ractx *_ra252d6ad5Ctx) execute() {
	__ractx._ra252d6ad5Step1()
	__ractx._ra252d6ad5Step2()
	__ractx._ra252d6ad5If3()
	__ractx._ra252d6ad5Step7()
	__ractx._ra252d6ad5If8()
	__ractx._ra252d6ad5Step12()
	__ractx._ra252d6ad5If13()
	__ractx._ra252d6ad5Step17()
	__ractx._ra252d6ad5If18()
	{
		deferFn := __ractx.v10.Body.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra252d6ad5Step22()
	__ractx._ra252d6ad5If23()
	{
		__ractx.t5, __ractx.t6 = __ractx.v10, __ractx.v11
		panic(_ra252d6ad5Return)
	}
}

var _ra252d6ad5Return = &struct{}{}

type _ra252d6ad5Loop struct {
	id        int
	breakLoop bool
}

func _ra252d6ad5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra252d6ad5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra252d6ad5Return {
		panic(value)
	}
}
func _ra252d6ad5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra252d6ad5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra252d6ad5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra252d6ad5Loop)
	if !_ra252d6ad5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra252d6ad5LoopMatches(signal _ra252d6ad5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra252d6ad5All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra252d6ad5Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func toolPayload(name string) map[string]any {
	return map[string]any{"name": name, "description": name + " tool", "parameters": map[string]any{}}
}
func TestConfigurationBindingFillsAndEchoes(t *testing.T) {
	__ractx := &_ra6af25edcCtx{v0: t}
	defer func() {
		value := recover()
		_ra6af25edcRecoverReturn(value)
	}()
	defer func() {
		_ra6af25edcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
