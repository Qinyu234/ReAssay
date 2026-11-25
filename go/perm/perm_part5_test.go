package perm

func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step19() {
	__ractx.v8.Kinds = append(__ractx.v8.Kinds, KindDelegate)
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Cond21() bool {
	return __ractx.v9 == nil
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9IfInit22() {
	_, __ractx.v9 = Grant(__ractx.v8)
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Step24() {
	__ractx.v0.Fatal("requesting the delegate kind with Delegate=false should be rejected")
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9Then23() {
	__ractx._ra8f875fb9Step24()
}
func (__ractx *_ra8f875fb9Ctx) _ra8f875fb9If20() {
	__ractx._ra8f875fb9IfInit22()
	if __ractx._ra8f875fb9Cond21() {
		__ractx._ra8f875fb9Then23()
	}
}
func (__ractx *_ra8f875fb9Ctx) execute() {
	__ractx._ra8f875fb9Step1()
	__ractx._ra8f875fb9Step2()
	__ractx._ra8f875fb9Step3()
	__ractx._ra8f875fb9Step4()
	__ractx._ra8f875fb9If5()
	__ractx._ra8f875fb9Step10()
	__ractx._ra8f875fb9Step11()
	__ractx._ra8f875fb9Step12()
	__ractx._ra8f875fb9If13()
	__ractx._ra8f875fb9Step18()
	__ractx._ra8f875fb9Step19()
	__ractx._ra8f875fb9If20()
}

var _ra8f875fb9Return = &struct{}{}

type _ra8f875fb9Loop struct {
	id        int
	breakLoop bool
}

func _ra8f875fb9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8f875fb9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8f875fb9Return {
		panic(value)
	}
}
func _ra8f875fb9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8f875fb9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8f875fb9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8f875fb9Loop)
	if !_ra8f875fb9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8f875fb9LoopMatches(signal _ra8f875fb9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8f875fb9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8f875fb9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
