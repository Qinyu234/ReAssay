package persona

import "errors"

func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIfInit34() {
	_, __ractx.v8 = __ractx.v1.PublishPersona(Persona{ID: "ok",
		Name: "x", Prompt: "y", Skills: []SkillRef{{ID: "BAD"}}}, 0)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aStep36() {
	__ractx.v0.Fatalf("invalid skill reference = %v", __ractx.v8)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aThen35() {
	__ractx._ra83c7bf8aStep36()
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIf32() {
	__ractx._ra83c7bf8aIfInit34()
	if __ractx._ra83c7bf8aCond33() {
		__ractx._ra83c7bf8aThen35()
	}
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aCond38() bool {
	return !errors.Is(__ractx.v9, ErrNotFound)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIfInit39() {
	_, __ractx.v9 = __ractx.v1.Resolve("general", 0, []SkillRef{{ID: "missing"}})
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aStep41() {
	__ractx.v0.Fatalf("resolve unknown skill = %v", __ractx.v9)
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aThen40() {
	__ractx._ra83c7bf8aStep41()
}
func (__ractx *_ra83c7bf8aCtx) _ra83c7bf8aIf37() {
	__ractx._ra83c7bf8aIfInit39()
	if __ractx._ra83c7bf8aCond38() {
		__ractx._ra83c7bf8aThen40()
	}
}
func (__ractx *_ra83c7bf8aCtx) execute() {
	__ractx._ra83c7bf8aStep1()
	__ractx._ra83c7bf8aIf2()
	__ractx._ra83c7bf8aIf7()
	__ractx._ra83c7bf8aIf12()
	__ractx._ra83c7bf8aIf17()
	__ractx._ra83c7bf8aIf22()
	__ractx._ra83c7bf8aIf27()
	__ractx._ra83c7bf8aIf32()
	__ractx._ra83c7bf8aIf37()
}

var _ra83c7bf8aReturn = &struct{}{}

type _ra83c7bf8aLoop struct {
	id        int
	breakLoop bool
}

func _ra83c7bf8aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra83c7bf8aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra83c7bf8aReturn {
		panic(value)
	}
}
func _ra83c7bf8aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra83c7bf8aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra83c7bf8aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra83c7bf8aLoop)
	if !_ra83c7bf8aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra83c7bf8aLoopMatches(signal _ra83c7bf8aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra83c7bf8aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
