package modelserver

import "net/http"

func (__ractx *_ra9ffc20a3Ctx) _ra9ffc20a3Then7() {
	{
		__ractx.t1, __ractx.t2 = 0, fail(errInvalid, "limit must be a positive integer")
		panic(_ra9ffc20a3Return)
	}
}
func (__ractx *_ra9ffc20a3Ctx) _ra9ffc20a3If5() {
	if __ractx._ra9ffc20a3Cond6() {
		__ractx._ra9ffc20a3Then7()
	}
}
func (__ractx *_ra9ffc20a3Ctx) execute() {
	__ractx._ra9ffc20a3If1()
	__ractx._ra9ffc20a3Step4()
	__ractx._ra9ffc20a3If5()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra9ffc20a3Return)
	}
}

var _ra9ffc20a3Return = &struct{}{}

type _ra9ffc20a3Loop struct {
	id        int
	breakLoop bool
}

func _ra9ffc20a3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9ffc20a3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9ffc20a3Return {
		panic(value)
	}
}
func _ra9ffc20a3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9ffc20a3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9ffc20a3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9ffc20a3Loop)
	if !_ra9ffc20a3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9ffc20a3LoopMatches(signal _ra9ffc20a3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9ffc20a3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9ffc20a3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) handleSessionAppend(w http.ResponseWriter, r *http.Request) {
	__ractx := &_ra6284670fCtx{v0: s, v1: w, v2: r}
	defer func() {
		value := recover()
		_ra6284670fRecoverReturn(value)
	}()
	defer func() {
		_ra6284670fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
