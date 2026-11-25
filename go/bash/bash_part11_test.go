package bash

func (__ractx *_ra9726480aCtx) _ra9726480aStep28() {
	__ractx.v0.Fatal("cp created parent directory a/")
}
func (__ractx *_ra9726480aCtx) _ra9726480aThen27() {
	__ractx._ra9726480aStep28()
}
func (__ractx *_ra9726480aCtx) _ra9726480aIf24() {
	__ractx._ra9726480aIfInit26()
	if __ractx._ra9726480aCond25() {
		__ractx._ra9726480aThen27()
	}
}
func (__ractx *_ra9726480aCtx) _ra9726480aCond30() bool {
	return len(__ractx.v7) != 1 || __ractx.v7[0] != "src"
}
func (__ractx *_ra9726480aCtx) _ra9726480aIfInit31() {
	__ractx.v7, _ = __ractx.v1.List()
}
func (__ractx *_ra9726480aCtx) _ra9726480aStep33() {
	__ractx.v0.Fatalf("world was modified: %v", __ractx.v7)
}
func (__ractx *_ra9726480aCtx) _ra9726480aThen32() {
	__ractx._ra9726480aStep33()
}
func (__ractx *_ra9726480aCtx) _ra9726480aIf29() {
	__ractx._ra9726480aIfInit31()
	if __ractx._ra9726480aCond30() {
		__ractx._ra9726480aThen32()
	}
}
func (__ractx *_ra9726480aCtx) execute() {
	__ractx._ra9726480aStep1()
	__ractx._ra9726480aIf2()
	__ractx._ra9726480aIf6()
	__ractx._ra9726480aStep11()
	__ractx._ra9726480aIf12()
	__ractx._ra9726480aIf16()
	__ractx._ra9726480aIf20()
	__ractx._ra9726480aIf24()
	__ractx._ra9726480aIf29()
}

var _ra9726480aReturn = &struct{}{}

type _ra9726480aLoop struct {
	id        int
	breakLoop bool
}

func _ra9726480aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9726480aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9726480aReturn {
		panic(value)
	}
}
func _ra9726480aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9726480aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9726480aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9726480aLoop)
	if !_ra9726480aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9726480aLoopMatches(signal _ra9726480aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9726480aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
