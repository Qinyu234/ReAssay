package telemetry

import "context"

func _rae49a3462RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae49a3462RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae49a3462Return {
		panic(value)
	}
}
func _rae49a3462RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae49a3462RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae49a3462RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae49a3462Loop)
	if !_rae49a3462LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae49a3462LoopMatches(signal _rae49a3462Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae49a3462All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae49a3462Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (e *spanExporter) Shutdown(context.Context) error {
	return nil
}
func (r *Recorder) writeLine(line []byte) (result1 error) {
	__ractx := &_ra6f1e05d7Ctx{v0: r, v1: line}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra6f1e05d7RecoverReturn(value)
	}()
	defer func() {
		_ra6f1e05d7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6f1e05d7Ctx struct {
	v0     *Recorder
	v1     []byte
	t2     error
	v3     error
	v4     error
	defers []func()
}

func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7Step1() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7Cond3() bool {
	return __ractx.v0.file == nil
}
func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7Then4() {
	{
		__ractx.t2 = nil
		panic(_ra6f1e05d7Return)
	}
}
func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7If2() {
	if __ractx._ra6f1e05d7Cond3() {
		__ractx._ra6f1e05d7Then4()
	}
}
func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7Cond6() bool {
	return __ractx.v3 != nil
}
