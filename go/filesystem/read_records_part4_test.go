package filesystem

import "reassay/world"

func (__ractx *_ra70a219e4Ctx) _ra70a219e4If13() {
	if __ractx._ra70a219e4Cond14() {
		__ractx._ra70a219e4Then15()
	}
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Cond18() bool {
	return __ractx.v5.Digest != world.DigestOf([]byte("hello\n")) || __ractx.v5.Dir
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Step20() {
	__ractx.v0.Fatalf("digest is wrong: %+v", __ractx.v5)
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Then19() {
	__ractx._ra70a219e4Step20()
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4If17() {
	if __ractx._ra70a219e4Cond18() {
		__ractx._ra70a219e4Then19()
	}
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Cond22() bool {
	return __ractx.v6 != __ractx.v3
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4IfInit23() {
	__ractx.v6 = chainLen(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Step25() {
	__ractx.v0.Fatalf("read entered the chain: %d -> %d", __ractx.v3, __ractx.v6)
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4Then24() {
	__ractx._ra70a219e4Step25()
}
func (__ractx *_ra70a219e4Ctx) _ra70a219e4If21() {
	__ractx._ra70a219e4IfInit23()
	if __ractx._ra70a219e4Cond22() {
		__ractx._ra70a219e4Then24()
	}
}
func (__ractx *_ra70a219e4Ctx) execute() {
	__ractx._ra70a219e4Step1()
	__ractx._ra70a219e4Step2()
	__ractx._ra70a219e4Step3()
	__ractx._ra70a219e4If4()
	__ractx._ra70a219e4If8()
	__ractx._ra70a219e4Step12()
	__ractx._ra70a219e4If13()
	__ractx._ra70a219e4If17()
	__ractx._ra70a219e4If21()
}

var _ra70a219e4Return = &struct{}{}

type _ra70a219e4Loop struct {
	id        int
	breakLoop bool
}

func _ra70a219e4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra70a219e4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra70a219e4Return {
		panic(value)
	}
}
func _ra70a219e4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra70a219e4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra70a219e4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra70a219e4Loop)
	if !_ra70a219e4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra70a219e4LoopMatches(signal _ra70a219e4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
