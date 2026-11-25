package telemetry

import (
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func (__ractx *_ra170598eaCtx) _ra170598eaCond2() bool {
	return __ractx.v2 == nil || __ractx.v1 == nil
}
func (__ractx *_ra170598eaCtx) _ra170598eaThen3() {
	{
		panic(_ra170598eaReturn)
	}
}
func (__ractx *_ra170598eaCtx) _ra170598eaIf1() {
	if __ractx._ra170598eaCond2() {
		__ractx._ra170598eaThen3()
	}
}
func (__ractx *_ra170598eaCtx) _ra170598eaCond5() bool {
	return !trace.SpanContextFromContext(__ractx.v1).IsValid()
}
func (__ractx *_ra170598eaCtx) _ra170598eaThen6() {
	{
		panic(_ra170598eaReturn)
	}
}
func (__ractx *_ra170598eaCtx) _ra170598eaIf4() {
	if __ractx._ra170598eaCond5() {
		__ractx._ra170598eaThen6()
	}
}
func (__ractx *_ra170598eaCtx) _ra170598eaStep7() {
	traceContextPropagator.Inject(__ractx.v1, propagation.HeaderCarrier(__ractx.v2))
}
func (__ractx *_ra170598eaCtx) execute() {
	__ractx._ra170598eaIf1()
	__ractx._ra170598eaIf4()
	__ractx._ra170598eaStep7()
}

var _ra170598eaReturn = &struct{}{}

type _ra170598eaLoop struct {
	id        int
	breakLoop bool
}

func _ra170598eaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra170598eaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra170598eaReturn {
		panic(value)
	}
}
func _ra170598eaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra170598eaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra170598eaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra170598eaLoop)
	if !_ra170598eaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra170598eaLoopMatches(signal _ra170598eaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra170598eaAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra170598eaAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
