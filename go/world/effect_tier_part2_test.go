package world

func (__ractx *_ra748abd13Ctx) _ra748abd13IfInit18() {
	_, __ractx.v4 = EffectPair(Effect{Tier: 1, Resource: "git", Identity: "x"})
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Step20() {
	__ractx.v0.Fatal("tier 1 passed without a compensation action: an unexplained " + "compensation is no compensation")
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Then19() {
	__ractx._ra748abd13Step20()
}
func (__ractx *_ra748abd13Ctx) _ra748abd13If16() {
	__ractx._ra748abd13IfInit18()
	if __ractx._ra748abd13Cond17() {
		__ractx._ra748abd13Then19()
	}
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Cond22() bool {
	return __ractx.v5 == nil
}
func (__ractx *_ra748abd13Ctx) _ra748abd13IfInit23() {
	_, __ractx.v5 = EffectPair(Effect{Tier: 3, Resource: "x", Compensation: "y"})
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Step25() {
	__ractx.v0.Fatal("tier 3 was accepted: only tiers 1 and 2 are supported")
}
func (__ractx *_ra748abd13Ctx) _ra748abd13Then24() {
	__ractx._ra748abd13Step25()
}
func (__ractx *_ra748abd13Ctx) _ra748abd13If21() {
	__ractx._ra748abd13IfInit23()
	if __ractx._ra748abd13Cond22() {
		__ractx._ra748abd13Then24()
	}
}
func (__ractx *_ra748abd13Ctx) execute() {
	__ractx._ra748abd13If1()
	__ractx._ra748abd13If6()
	__ractx._ra748abd13If11()
	__ractx._ra748abd13If16()
	__ractx._ra748abd13If21()
}

var _ra748abd13Return = &struct{}{}

type _ra748abd13Loop struct {
	id        int
	breakLoop bool
}

func _ra748abd13RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra748abd13RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra748abd13Return {
		panic(value)
	}
}
func _ra748abd13RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra748abd13RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra748abd13RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra748abd13Loop)
	if !_ra748abd13LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra748abd13LoopMatches(signal _ra748abd13Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra748abd13All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
