package modelserver

import "context"

func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2If11() {
	if __ractx._ra7bf073a2Cond12() {
		__ractx._ra7bf073a2Then13()
	}
}
func (__ractx *_ra7bf073a2Ctx) execute() {
	__ractx._ra7bf073a2Step1()
	__ractx._ra7bf073a2If2()
	__ractx._ra7bf073a2Step10()
	__ractx._ra7bf073a2If11()
}

var _ra7bf073a2Return = &struct{}{}

type _ra7bf073a2Loop struct {
	id        int
	breakLoop bool
}

func _ra7bf073a2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7bf073a2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7bf073a2Return {
		panic(value)
	}
}
func _ra7bf073a2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7bf073a2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7bf073a2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7bf073a2Loop)
	if !_ra7bf073a2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7bf073a2LoopMatches(signal _ra7bf073a2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7bf073a2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7bf073a2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) call(ctx context.Context, req ChatRequest,
	onDelta func(string)) (result1 *ChatResponse, result2 []string, result3 error) {
	__ractx := &_raaefd69cCtx{v0: s, v1: ctx, v2: req, v3: onDelta}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		result3 = __ractx.t6
		_raaefd69cRecoverReturn(value)
	}()
	defer func() {
		_raaefd69cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}
