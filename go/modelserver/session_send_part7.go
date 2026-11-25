package modelserver

import "context"

type _ra42bc189aLoop struct {
	id        int
	breakLoop bool
}

func _ra42bc189aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra42bc189aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra42bc189aReturn {
		panic(value)
	}
}
func _ra42bc189aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra42bc189aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra42bc189aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra42bc189aLoop)
	if !_ra42bc189aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra42bc189aLoopMatches(signal _ra42bc189aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra42bc189aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra42bc189aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) deliverSessionChat(ctx context.Context,
	id string, chat ChatRequest, digest string) (result1 *ChatResponse, result2 error) {
	__ractx := &_ra8f53ae00Ctx{v0: s, v1: ctx, v2: id, v3: chat, v4: digest}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		_ra8f53ae00RecoverReturn(value)
	}()
	defer func() {
		_ra8f53ae00RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8f53ae00Ctx struct {
	v0     *Server
	v1     context.Context
	v2     string
	v3     ChatRequest
	v4     string
	t5     *ChatResponse
	t6     error
	v7     beginOutcome
	v8     error
	v9     *Receipt
	v10    error
	defers []func()
}

func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00Step1() {
	__ractx.v7, __ractx.v8 = __ractx.v0.begin(__ractx.v2, __ractx.v3.ID, __ractx.v4)
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00Cond3() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra8f53ae00Ctx) _ra8f53ae00Then4() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v8
		panic(_ra8f53ae00Return)
	}
}
