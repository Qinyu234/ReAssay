package llm

func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep24() {
	__ractx.v0.Fatalf("only output_text should be concatenated, got %q", __ractx.v3.Text)
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dThen23() {
	__ractx._ra3acacb3dStep24()
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dIf21() {
	if __ractx._ra3acacb3dCond22() {
		__ractx._ra3acacb3dThen23()
	}
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dCond26() bool {
	return __ractx.v3.Usage.Input != 18
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep28() {
	__ractx.v0.Fatalf("usage is not aligned: %+v", __ractx.v3.Usage)
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dThen27() {
	__ractx._ra3acacb3dStep28()
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dIf25() {
	if __ractx._ra3acacb3dCond26() {
		__ractx._ra3acacb3dThen27()
	}
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dCond30() bool {
	return __ractx.v3.Usage.Output != 2 || __ractx.v3.Usage.Reasoning != 1
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep32() {
	__ractx.v0.Fatalf("Responses reasoning tokens were not parsed: %+v", __ractx.v3.Usage)
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dThen31() {
	__ractx._ra3acacb3dStep32()
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dIf29() {
	if __ractx._ra3acacb3dCond30() {
		__ractx._ra3acacb3dThen31()
	}
}
func (__ractx *_ra3acacb3dCtx) execute() {
	__ractx._ra3acacb3dStep1()
	__ractx._ra3acacb3dStep2()
	__ractx._ra3acacb3dStep3()
	__ractx._ra3acacb3dIf4()
	__ractx._ra3acacb3dIf8()
	__ractx._ra3acacb3dStep12()
	__ractx._ra3acacb3dIf13()
	__ractx._ra3acacb3dIf17()
	__ractx._ra3acacb3dIf21()
	__ractx._ra3acacb3dIf25()
	__ractx._ra3acacb3dIf29()
}

var _ra3acacb3dReturn = &struct{}{}

type _ra3acacb3dLoop struct {
	id        int
	breakLoop bool
}

func _ra3acacb3dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3acacb3dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3acacb3dReturn {
		panic(value)
	}
}
func _ra3acacb3dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3acacb3dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3acacb3dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3acacb3dLoop)
	if !_ra3acacb3dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
