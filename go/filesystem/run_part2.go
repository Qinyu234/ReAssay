package filesystem

import "time"

func (__ractx *_ra257a6f4dCtx) execute() {
	__ractx._ra257a6f4dStep1()
	__ractx._ra257a6f4dIf2()
	__ractx._ra257a6f4dIf5()
	__ractx._ra257a6f4dIf8()
	__ractx._ra257a6f4dStep12()
	{
		__ractx.t4 = __ractx.v0.executeProgram(executeProgramArgs{ctx: __ractx.v1,
			atoms: __ractx.v6.Atoms, stages: __ractx.v7, userID: __ractx.v2.UserID(), call: __ractx.v3, start: __ractx.v5})
		panic(_ra257a6f4dReturn)
	}
}

var _ra257a6f4dReturn = &struct{}{}

type _ra257a6f4dLoop struct {
	id        int
	breakLoop bool
}

func _ra257a6f4dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra257a6f4dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra257a6f4dReturn {
		panic(value)
	}
}
func _ra257a6f4dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra257a6f4dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra257a6f4dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra257a6f4dLoop)
	if !_ra257a6f4dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra257a6f4dLoopMatches(signal _ra257a6f4dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra257a6f4dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra257a6f4dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func failureReply(reply Reply, start time.Time, err error, exit int) Reply {
	reply.Err = err
	reply.Exit = exit
	reply.Wall = time.Since(start)
	return reply
}
