package world

func (__ractx *_ra87485b98Ctx) _ra87485b98Cond19() bool {
	return __ractx.v7.Kind != KindUndo
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Step21() {
	__ractx.v0.Fatalf("tail record kind = %q, want %q", __ractx.v7.Kind, KindUndo)
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Then20() {
	__ractx._ra87485b98Step21()
}
func (__ractx *_ra87485b98Ctx) _ra87485b98If18() {
	if __ractx._ra87485b98Cond19() {
		__ractx._ra87485b98Then20()
	}
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Cond23() bool {
	return __ractx.v7.TraceID != "trace-1" || __ractx.v7.SpanID != "span-1"
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Step25() {
	__ractx.v0.Fatalf("undo record has no trace: %+v", __ractx.v7)
}
func (__ractx *_ra87485b98Ctx) _ra87485b98Then24() {
	__ractx._ra87485b98Step25()
}
func (__ractx *_ra87485b98Ctx) _ra87485b98If22() {
	if __ractx._ra87485b98Cond23() {
		__ractx._ra87485b98Then24()
	}
}
func (__ractx *_ra87485b98Ctx) execute() {
	__ractx._ra87485b98Step1()
	__ractx._ra87485b98If2()
	__ractx._ra87485b98Step6()
	__ractx._ra87485b98If7()
	__ractx._ra87485b98Step12()
	__ractx._ra87485b98If13()
	__ractx._ra87485b98Step17()
	__ractx._ra87485b98If18()
	__ractx._ra87485b98If22()
}

var _ra87485b98Return = &struct{}{}

type _ra87485b98Loop struct {
	id        int
	breakLoop bool
}

func _ra87485b98RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra87485b98RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra87485b98Return {
		panic(value)
	}
}
func _ra87485b98RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra87485b98RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra87485b98RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra87485b98Loop)
	if !_ra87485b98LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra87485b98LoopMatches(signal _ra87485b98Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra87485b98All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
