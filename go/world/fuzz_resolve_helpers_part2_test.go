package world_test

func (__ractx *_raf097adaeCtx) execute() {
	__ractx._raf097adaeStep1()
	__ractx._raf097adaeIf2()
	__ractx._raf097adaeStep7()
	__ractx._raf097adaeIf8()
	__ractx._raf097adaeIf12()
	{
		__ractx.t1 = __ractx.v5
		panic(_raf097adaeReturn)
	}
}

var _raf097adaeReturn = &struct{}{}

type _raf097adaeLoop struct {
	id        int
	breakLoop bool
}

func _raf097adaeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf097adaeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf097adaeReturn {
		panic(value)
	}
}
func _raf097adaeRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf097adaeRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf097adaeRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf097adaeLoop)
	if !_raf097adaeLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf097adaeLoopMatches(signal _raf097adaeLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf097adaeAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf097adaeAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func fuzzResolveSeeds() []string {
	return []string{"known.txt", "", "../outside.txt",
		`..\outside.txt`, "/outside.txt", `C:\outside.txt`, "a/../outside.txt", "known.txt/", ".env", `\\?\C:\outside.txt`}
}
