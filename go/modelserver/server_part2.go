package modelserver

import (
	"io"
	"path/filepath"
)

func (__ractx *_ra6ba246feCtx) _ra6ba246feIf6() {
	if __ractx._ra6ba246feCond7() {
		__ractx._ra6ba246feThen8()
	}
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feStep9() {
	__ractx.v6, __ractx.v4 = newEndpointPolicy(__ractx.v0)
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feCond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feStep13() {
	__ractx.v5.close()
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feThen12() {
	__ractx._ra6ba246feStep13()
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_ra6ba246feReturn)
	}
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feIf10() {
	if __ractx._ra6ba246feCond11() {
		__ractx._ra6ba246feThen12()
	}
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feStep14() {
	__ractx.v7 = &Server{root: __ractx.v3,
		client: defaultClient(__ractx.v0.Client),
		seats:  defaultSeats(__ractx.v0.Seats), now: defaultClock(__ractx.v0.Now),
		token: __ractx.v5.token, configurations: __ractx.v5.configurations,
		sessions: __ractx.v5.sessions, recorder: __ractx.v5.recorder,
		endpoints: __ractx.v6, locks: newSessionLocks(),
		flights: newFlightRegistry(), usage: &ledger{path: filepath.Join(__ractx.v3,
			"usage.jsonl")}, closers: []io.Closer{__ractx.v5.sessions, __ractx.v5.configurations, __ractx.v5.recorder}}
}
func (__ractx *_ra6ba246feCtx) _ra6ba246feStep15() {
	__ractx.v7.registerRoutes()
}
func (__ractx *_ra6ba246feCtx) execute() {
	__ractx._ra6ba246feStep1()
	__ractx._ra6ba246feIf2()
	__ractx._ra6ba246feStep5()
	__ractx._ra6ba246feIf6()
	__ractx._ra6ba246feStep9()
	__ractx._ra6ba246feIf10()
	__ractx._ra6ba246feStep14()
	__ractx._ra6ba246feStep15()
	{
		__ractx.t1, __ractx.t2 = __ractx.v7, nil
		panic(_ra6ba246feReturn)
	}
}

var _ra6ba246feReturn = &struct{}{}

type _ra6ba246feLoop struct {
	id        int
	breakLoop bool
}

func _ra6ba246feRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6ba246feRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6ba246feReturn {
		panic(value)
	}
}
func _ra6ba246feRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6ba246feRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6ba246feRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6ba246feLoop)
	if !_ra6ba246feLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6ba246feLoopMatches(signal _ra6ba246feLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
