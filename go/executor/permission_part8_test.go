package executor

func (__ractx *_ra76b1342eCtx) _ra76b1342eStep6() {
	__ractx.v3, __ractx.v2 = (&Executor{}).plan(__ractx.v1, "s1",
		Call{ID: "call-write", Name: "write", Arguments: `{"path":"a.txt","content":"two\n"}`})
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eCond8() bool {
	return __ractx.v2 != nil || __ractx.v3.Denied
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eStep10() {
	__ractx.v0.Fatalf("the default capability should allow writes: op=%+v err=%v", __ractx.v3, __ractx.v2)
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eThen9() {
	__ractx._ra76b1342eStep10()
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eIf7() {
	if __ractx._ra76b1342eCond8() {
		__ractx._ra76b1342eThen9()
	}
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eCond12() bool {
	return _raAny(func() bool {
		return __ractx.v3.Kind != "write"
	}, func() bool {
		return __ractx.v3.Path != "a.txt"
	}, func() bool {
		return __ractx.v3.Reversibility != "reversible"
	})
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eStep14() {
	__ractx.v0.Fatalf("write plan = %+v", __ractx.v3)
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eThen13() {
	__ractx._ra76b1342eStep14()
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eIf11() {
	if __ractx._ra76b1342eCond12() {
		__ractx._ra76b1342eThen13()
	}
}
func (__ractx *_ra76b1342eCtx) execute() {
	__ractx._ra76b1342eStep1()
	__ractx._ra76b1342eIf2()
	__ractx._ra76b1342eStep6()
	__ractx._ra76b1342eIf7()
	__ractx._ra76b1342eIf11()
}

var _ra76b1342eReturn = &struct{}{}

type _ra76b1342eLoop struct {
	id        int
	breakLoop bool
}

func _ra76b1342eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra76b1342eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra76b1342eReturn {
		panic(value)
	}
}
func _ra76b1342eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra76b1342eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra76b1342eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra76b1342eLoop)
	if !_ra76b1342eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra76b1342eLoopMatches(signal _ra76b1342eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra76b1342eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
