package store

func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep41() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbThen40() {
	__ractx._rabbfe11bbStep41()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbIf38() {
	if __ractx._rabbfe11bbCond39() {
		__ractx._rabbfe11bbThen40()
	}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbCond43() bool {
	return len(__ractx.v17) != 3
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep45() {
	__ractx.v0.Fatalf("List returned %d sessions, want 3", len(__ractx.v17))
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbThen44() {
	__ractx._rabbfe11bbStep45()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbIf42() {
	if __ractx._rabbfe11bbCond43() {
		__ractx._rabbfe11bbThen44()
	}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep46() {
	__ractx.v18 = map[string]Header{}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbRangeValue48() {
	__ractx.t22 = __ractx.v17
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep50() {
	__ractx.v18[__ractx.v19.ID()] = __ractx.v19.Header
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbLoop49() {
	__ractx._rabbfe11bbStep50()
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbRange47() {
	__ractx._rabbfe11bbRangeValue48()
	for _, __ractx.v19 = range __ractx.t22 {
		if _rabbfe11bbRunLoop(2, func() {
			__ractx._rabbfe11bbLoop49()
		}) {
			return
		}
	}
}
func (__ractx *_rabbfe11bbCtx) _rabbfe11bbStep51() {
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v18[__ractx.v4.ID()], parent: __ractx.v2.ID(), root: __ractx.v2.ID(), depth: 1, kind: "subagent"})
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v18[__ractx.v5.ID()], parent: __ractx.v4.ID(), root: __ractx.v2.ID(), depth: 2, kind: "subagent"})
}
func (__ractx *_rabbfe11bbCtx) execute() {
	__ractx._rabbfe11bbStep1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rabbfe11bbStep2()
	__ractx._rabbfe11bbIf3()
	__ractx._rabbfe11bbStep7()
	__ractx._rabbfe11bbIf8()
	__ractx._rabbfe11bbStep12()
	__ractx._rabbfe11bbIf13()
	__ractx._rabbfe11bbStep17()
	__ractx._rabbfe11bbIf18()
	__ractx._rabbfe11bbIf23()
	__ractx._rabbfe11bbRange28()
	__ractx._rabbfe11bbStep37()
	__ractx._rabbfe11bbIf38()
	__ractx._rabbfe11bbIf42()
	__ractx._rabbfe11bbStep46()
	__ractx._rabbfe11bbRange47()
	__ractx._rabbfe11bbStep51()
}

var _rabbfe11bbReturn = &struct{}{}

type _rabbfe11bbLoop struct {
	id        int
	breakLoop bool
}

func _rabbfe11bbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
