package world

import "reflect"

func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192If38() {
	if __ractx._ra1a1e5192Cond39() {
		__ractx._ra1a1e5192Then40()
	}
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Cond43() bool {
	return !reflect.DeepEqual(__ractx.v10.Changed, []string{"a.txt"})
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step45() {
	__ractx.v0.Fatalf("changed = %v", __ractx.v10.Changed)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Then44() {
	__ractx._ra1a1e5192Step45()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192If42() {
	if __ractx._ra1a1e5192Cond43() {
		__ractx._ra1a1e5192Then44()
	}
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Cond47() bool {
	return !reflect.DeepEqual(__ractx.v10.Removed, []string{"b.txt"})
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Step49() {
	__ractx.v0.Fatalf("removed = %v", __ractx.v10.Removed)
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192Then48() {
	__ractx._ra1a1e5192Step49()
}
func (__ractx *_ra1a1e5192Ctx) _ra1a1e5192If46() {
	if __ractx._ra1a1e5192Cond47() {
		__ractx._ra1a1e5192Then48()
	}
}
func (__ractx *_ra1a1e5192Ctx) execute() {
	__ractx._ra1a1e5192Step1()
	__ractx._ra1a1e5192If2()
	__ractx._ra1a1e5192If7()
	__ractx._ra1a1e5192Step12()
	__ractx._ra1a1e5192If13()
	__ractx._ra1a1e5192If17()
	__ractx._ra1a1e5192If22()
	__ractx._ra1a1e5192If27()
	__ractx._ra1a1e5192Step32()
	__ractx._ra1a1e5192If33()
	__ractx._ra1a1e5192Step37()
	__ractx._ra1a1e5192If38()
	__ractx._ra1a1e5192If42()
	__ractx._ra1a1e5192If46()
}

var _ra1a1e5192Return = &struct{}{}

type _ra1a1e5192Loop struct {
	id        int
	breakLoop bool
}

func _ra1a1e5192RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1a1e5192RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1a1e5192Return {
		panic(value)
	}
}
func _ra1a1e5192RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1a1e5192RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1a1e5192RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1a1e5192Loop)
	if !_ra1a1e5192LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1a1e5192LoopMatches(signal _ra1a1e5192Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
