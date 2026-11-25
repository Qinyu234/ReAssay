package telemetry

import "context"

func From(ctx context.Context) (result1 *Recorder) {
	__ractx := &_raa098c908Ctx{v0: ctx}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raa098c908RecoverReturn(value)
	}()
	defer func() {
		_raa098c908RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa098c908Ctx struct {
	v0     context.Context
	t1     *Recorder
	v2     *Recorder
	v3     bool
	defers []func()
}

func (__ractx *_raa098c908Ctx) _raa098c908Cond2() bool {
	return __ractx.v0 != nil
}
func (__ractx *_raa098c908Ctx) _raa098c908Cond5() bool {
	return __ractx.v3 && __ractx.v2 != nil
}
func (__ractx *_raa098c908Ctx) _raa098c908IfInit6() {
	__ractx.v2, __ractx.v3 = __ractx.v0.Value(recorderKey{}).(*Recorder)
}
func (__ractx *_raa098c908Ctx) _raa098c908Then7() {
	{
		__ractx.t1 = __ractx.v2
		panic(_raa098c908Return)
	}
}
func (__ractx *_raa098c908Ctx) _raa098c908If4() {
	__ractx._raa098c908IfInit6()
	if __ractx._raa098c908Cond5() {
		__ractx._raa098c908Then7()
	}
}
func (__ractx *_raa098c908Ctx) _raa098c908Then3() {
	__ractx._raa098c908If4()
}
func (__ractx *_raa098c908Ctx) _raa098c908If1() {
	if __ractx._raa098c908Cond2() {
		__ractx._raa098c908Then3()
	}
}
func (__ractx *_raa098c908Ctx) execute() {
	__ractx._raa098c908If1()
	{
		__ractx.t1 = noopRecorder
		panic(_raa098c908Return)
	}
}

var _raa098c908Return = &struct{}{}

type _raa098c908Loop struct {
	id        int
	breakLoop bool
}

func _raa098c908RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa098c908RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa098c908Return {
		panic(value)
	}
}
func _raa098c908RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa098c908RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa098c908RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa098c908Loop)
	if !_raa098c908LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
