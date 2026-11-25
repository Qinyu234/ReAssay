package modelserver

import "net/http"

func (__ractx *_ra6284670fCtx) execute() {
	__ractx._ra6284670fIf1()
	{
		__ractx.v3 = *new(AppendSessionRequest)
	}
	__ractx._ra6284670fIf4()
	__ractx._ra6284670fStep9()
	__ractx._ra6284670fStep10()
	__ractx._ra6284670fIf11()
	__ractx._ra6284670fIf15()
	__ractx._ra6284670fStep19()
	__ractx._ra6284670fIf20()
	__ractx._ra6284670fStep24()
	{
		deferFn := __ractx.v9
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra6284670fStep25()
	__ractx._ra6284670fIf26()
	__ractx._ra6284670fIf30()
	__ractx._ra6284670fStep35()
}

var _ra6284670fReturn = &struct{}{}

type _ra6284670fLoop struct {
	id        int
	breakLoop bool
}

func _ra6284670fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6284670fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6284670fReturn {
		panic(value)
	}
}
func _ra6284670fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6284670fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6284670fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6284670fLoop)
	if !_ra6284670fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6284670fLoopMatches(signal _ra6284670fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6284670fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6284670fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) handleSessionKill(w http.ResponseWriter, r *http.Request) {
	__ractx := &_ra48525089Ctx{v0: s, v1: w, v2: r}
	defer func() {
		value := recover()
		_ra48525089RecoverReturn(value)
	}()
	defer func() {
		_ra48525089RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
