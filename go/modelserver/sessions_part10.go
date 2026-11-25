package modelserver

import "net/http"

func (__ractx *_ra48525089Ctx) _ra48525089If16() {
	__ractx._ra48525089IfInit18()
	if __ractx._ra48525089Cond17() {
		__ractx._ra48525089Then19()
	}
}
func (__ractx *_ra48525089Ctx) _ra48525089Step21() {
	writeJSON(__ractx.v1, http.StatusOK, viewSession(__ractx.v7))
}
func (__ractx *_ra48525089Ctx) execute() {
	__ractx._ra48525089If1()
	{
		__ractx.v3 = *new(KillSessionRequest)
	}
	__ractx._ra48525089If4()
	__ractx._ra48525089Step9()
	__ractx._ra48525089Step10()
	{
		deferFn := __ractx.v6
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra48525089Step11()
	__ractx._ra48525089If12()
	__ractx._ra48525089If16()
	__ractx._ra48525089Step21()
}

var _ra48525089Return = &struct{}{}

type _ra48525089Loop struct {
	id        int
	breakLoop bool
}

func _ra48525089RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra48525089RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra48525089Return {
		panic(value)
	}
}
func _ra48525089RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra48525089RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra48525089RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra48525089Loop)
	if !_ra48525089LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra48525089LoopMatches(signal _ra48525089Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra48525089All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra48525089Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) handleSessionSend(w http.ResponseWriter, r *http.Request) {
	__ractx := &_rab8d8eb71Ctx{v0: s, v1: w, v2: r}
	defer func() {
		value := recover()
		_rab8d8eb71RecoverReturn(value)
	}()
	defer func() {
		_rab8d8eb71RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
