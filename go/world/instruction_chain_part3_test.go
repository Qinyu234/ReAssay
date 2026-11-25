package world

func (__ractx *_rae49e0503Ctx) _rae49e0503If36() {
	if __ractx._rae49e0503Cond37() {
		__ractx._rae49e0503Then38()
	}
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond41() bool {
	return __ractx.v10 != "old\n"
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step43() {
	__ractx.v0.Fatalf("after undo: %q", __ractx.v10)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then42() {
	__ractx._rae49e0503Step43()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503If40() {
	if __ractx._rae49e0503Cond41() {
		__ractx._rae49e0503Then42()
	}
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step44() {
	__ractx.v11, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond46() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step48() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then47() {
	__ractx._rae49e0503Step48()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503If45() {
	if __ractx._rae49e0503Cond46() {
		__ractx._rae49e0503Then47()
	}
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond50() bool {
	return len(__ractx.v11) != 2
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step52() {
	__ractx.v0.Fatalf("chain has %d records, want 2", len(__ractx.v11))
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then51() {
	__ractx._rae49e0503Step52()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503If49() {
	if __ractx._rae49e0503Cond50() {
		__ractx._rae49e0503Then51()
	}
}
func (__ractx *_rae49e0503Ctx) execute() {
	__ractx._rae49e0503Step1()
	__ractx._rae49e0503If2()
	__ractx._rae49e0503If6()
	__ractx._rae49e0503Step11()
	__ractx._rae49e0503If12()
	__ractx._rae49e0503If16()
	__ractx._rae49e0503Step21()
	__ractx._rae49e0503If22()
	__ractx._rae49e0503If26()
	__ractx._rae49e0503If30()
	__ractx._rae49e0503Step35()
	__ractx._rae49e0503If36()
	__ractx._rae49e0503If40()
	__ractx._rae49e0503Step44()
	__ractx._rae49e0503If45()
	__ractx._rae49e0503If49()
}

var _rae49e0503Return = &struct{}{}

type _rae49e0503Loop struct {
	id        int
	breakLoop bool
}

func _rae49e0503RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae49e0503RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae49e0503Return {
		panic(value)
	}
}
