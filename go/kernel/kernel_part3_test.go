package kernel

import "reassay/hlc"

func (__ractx *_ra7bd21072Ctx) _ra7bd21072IfInit39() {
	_, __ractx.v7 = hlc.ParseStamp(__ractx.v6.Stamp)
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step41() {
	__ractx.v0.Fatalf("stamp is not a valid format: %v", __ractx.v7)
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Then40() {
	__ractx._ra7bd21072Step41()
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072If37() {
	__ractx._ra7bd21072IfInit39()
	if __ractx._ra7bd21072Cond38() {
		__ractx._ra7bd21072Then40()
	}
}
func (__ractx *_ra7bd21072Ctx) execute() {
	__ractx._ra7bd21072Step1()
	__ractx._ra7bd21072If2()
	__ractx._ra7bd21072If6()
	__ractx._ra7bd21072If10()
	__ractx._ra7bd21072If14()
	__ractx._ra7bd21072Step19()
	__ractx._ra7bd21072If20()
	__ractx._ra7bd21072If24()
	__ractx._ra7bd21072Step28()
	__ractx._ra7bd21072If29()
	__ractx._ra7bd21072If33()
	__ractx._ra7bd21072If37()
}

var _ra7bd21072Return = &struct{}{}

type _ra7bd21072Loop struct {
	id        int
	breakLoop bool
}

func _ra7bd21072RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7bd21072RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7bd21072Return {
		panic(value)
	}
}
func _ra7bd21072RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7bd21072RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7bd21072RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7bd21072Loop)
	if !_ra7bd21072LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7bd21072LoopMatches(signal _ra7bd21072Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7bd21072All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7bd21072Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
