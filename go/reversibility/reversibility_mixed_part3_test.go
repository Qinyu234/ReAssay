package reversibility

import "reassay/world"

func (__ractx *_ra53920988Ctx) _ra53920988Cond40() bool {
	return __ractx.v3 != 2
}
func (__ractx *_ra53920988Ctx) _ra53920988Step42() {
	__ractx.v0.Fatalf("external residual count = %d, want 2", __ractx.v3)
}
func (__ractx *_ra53920988Ctx) _ra53920988Then41() {
	__ractx._ra53920988Step42()
}
func (__ractx *_ra53920988Ctx) _ra53920988If39() {
	if __ractx._ra53920988Cond40() {
		__ractx._ra53920988Then41()
	}
}
func (__ractx *_ra53920988Ctx) _ra53920988Step43() {
	__ractx.v5 = Analyze([]world.Op{{Kind: world.KindCp,
		Path: "src/a", Dst: "src/b"}, {Kind: world.KindMkdir, Path: "src/new"}})
	assertReversiblePlan(__ractx.v0, __ractx.v5)
}
func (__ractx *_ra53920988Ctx) execute() {
	__ractx._ra53920988Step1()
	__ractx._ra53920988If2()
	__ractx._ra53920988If6()
	__ractx._ra53920988If10()
	__ractx._ra53920988Step14()
	__ractx._ra53920988If15()
	__ractx._ra53920988If19()
	__ractx._ra53920988If23()
	__ractx._ra53920988Step27()
	__ractx._ra53920988Range28()
	__ractx._ra53920988If39()
	__ractx._ra53920988Step43()
}

var _ra53920988Return = &struct{}{}

type _ra53920988Loop struct {
	id        int
	breakLoop bool
}

func _ra53920988RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra53920988RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra53920988Return {
		panic(value)
	}
}
func _ra53920988RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra53920988RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra53920988RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra53920988Loop)
	if !_ra53920988LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra53920988LoopMatches(signal _ra53920988Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra53920988All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra53920988Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
