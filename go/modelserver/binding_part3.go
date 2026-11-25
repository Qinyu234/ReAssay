package modelserver

import "reassay/configuration"

func applyBindingParams(req *ChatRequest, revision configuration.Revision) {
	__ractx := &_raa7cb73d6Ctx{v0: req, v1: revision}
	defer func() {
		value := recover()
		_raa7cb73d6RecoverReturn(value)
	}()
	defer func() {
		_raa7cb73d6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa7cb73d6Ctx struct {
	v0     *ChatRequest
	v1     configuration.Revision
	v2     float64
	defers []func()
}

func (__ractx *_raa7cb73d6Ctx) _raa7cb73d6Cond2() bool {
	return __ractx.v0.MaxTokens == 0 && __ractx.v1.Params.MaxOutput > 0
}
func (__ractx *_raa7cb73d6Ctx) _raa7cb73d6Step4() {
	__ractx.v0.MaxTokens = int(__ractx.v1.Params.MaxOutput)
}
func (__ractx *_raa7cb73d6Ctx) _raa7cb73d6Then3() {
	__ractx._raa7cb73d6Step4()
}
func (__ractx *_raa7cb73d6Ctx) _raa7cb73d6If1() {
	if __ractx._raa7cb73d6Cond2() {
		__ractx._raa7cb73d6Then3()
	}
}
func (__ractx *_raa7cb73d6Ctx) _raa7cb73d6Cond6() bool {
	return __ractx.v0.Temperature == nil && __ractx.v1.Params.Temperature > 0
}
func (__ractx *_raa7cb73d6Ctx) _raa7cb73d6Step8() {
	__ractx.v2 = __ractx.v1.Params.Temperature
	__ractx.v0.Temperature = &__ractx.v2
}
func (__ractx *_raa7cb73d6Ctx) _raa7cb73d6Then7() {
	__ractx._raa7cb73d6Step8()
}
func (__ractx *_raa7cb73d6Ctx) _raa7cb73d6If5() {
	if __ractx._raa7cb73d6Cond6() {
		__ractx._raa7cb73d6Then7()
	}
}
func (__ractx *_raa7cb73d6Ctx) execute() {
	__ractx._raa7cb73d6If1()
	__ractx._raa7cb73d6If5()
}

var _raa7cb73d6Return = &struct{}{}

type _raa7cb73d6Loop struct {
	id        int
	breakLoop bool
}

func _raa7cb73d6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa7cb73d6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa7cb73d6Return {
		panic(value)
	}
}
func _raa7cb73d6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa7cb73d6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa7cb73d6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa7cb73d6Loop)
	if !_raa7cb73d6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa7cb73d6LoopMatches(signal _raa7cb73d6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
