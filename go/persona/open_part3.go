package persona

import "fmt"

func (__ractx *_ra82c906faCtx) _ra82c906faThen35() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("%w: unknown catalog version %d", ErrInvalid, __ractx.v10.Version)
		panic(_ra82c906faReturn)
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faIf33() {
	if __ractx._ra82c906faCond34() {
		__ractx._ra82c906faThen35()
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faCond37() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra82c906faCtx) _ra82c906faIfInit38() {
	__ractx.v12 = __ractx.v6.load(__ractx.v10)
}
func (__ractx *_ra82c906faCtx) _ra82c906faThen39() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v12
		panic(_ra82c906faReturn)
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faIf36() {
	__ractx._ra82c906faIfInit38()
	if __ractx._ra82c906faCond37() {
		__ractx._ra82c906faThen39()
	}
}
func (__ractx *_ra82c906faCtx) execute() {
	__ractx._ra82c906faIf1()
	__ractx._ra82c906faStep5()
	__ractx._ra82c906faIf6()
	__ractx._ra82c906faIf9()
	__ractx._ra82c906faStep13()
	__ractx._ra82c906faIf14()
	__ractx._ra82c906faIf17()
	__ractx._ra82c906faIf25()
	{
		__ractx.v10 = *new(storedCatalog)
	}
	__ractx._ra82c906faIf29()
	__ractx._ra82c906faIf33()
	__ractx._ra82c906faIf36()
	{
		__ractx.t1, __ractx.t2 = __ractx.v6, nil
		panic(_ra82c906faReturn)
	}
}

var _ra82c906faReturn = &struct{}{}

type _ra82c906faLoop struct {
	id        int
	breakLoop bool
}

func _ra82c906faRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra82c906faRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra82c906faReturn {
		panic(value)
	}
}
func _ra82c906faRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra82c906faRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra82c906faRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra82c906faLoop)
	if !_ra82c906faLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra82c906faLoopMatches(signal _ra82c906faLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
