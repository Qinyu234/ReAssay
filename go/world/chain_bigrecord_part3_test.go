package world

func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIf35() {
	__ractx._raa8d7f0bdIfInit37()
	if __ractx._raa8d7f0bdCond36() {
		__ractx._raa8d7f0bdThen38()
	}
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdCond41() bool {
	return __ractx.v11 != nil
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIfInit42() {
	_, __ractx.v11 = __ractx.v2.Append("echo done > done.txt", nil)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep44() {
	__ractx.v0.Fatalf("append after the big record failed: %v", __ractx.v11)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdThen43() {
	__ractx._raa8d7f0bdStep44()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIf40() {
	__ractx._raa8d7f0bdIfInit42()
	if __ractx._raa8d7f0bdCond41() {
		__ractx._raa8d7f0bdThen43()
	}
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdCond46() bool {
	return __ractx.v3 != nil || len(__ractx.v8) != 2
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIfInit47() {
	__ractx.v8, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep49() {
	__ractx.v0.Fatalf("read %d records after append (err=%v), want 2", len(__ractx.v8), __ractx.v3)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdThen48() {
	__ractx._raa8d7f0bdStep49()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIf45() {
	__ractx._raa8d7f0bdIfInit47()
	if __ractx._raa8d7f0bdCond46() {
		__ractx._raa8d7f0bdThen48()
	}
}
func (__ractx *_raa8d7f0bdCtx) execute() {
	__ractx._raa8d7f0bdStep1()
	__ractx._raa8d7f0bdIf2()
	__ractx._raa8d7f0bdStep6()
	__ractx._raa8d7f0bdIf7()
	__ractx._raa8d7f0bdStep12()
	__ractx._raa8d7f0bdIf13()
	__ractx._raa8d7f0bdIf17()
	__ractx._raa8d7f0bdStep21()
	__ractx._raa8d7f0bdIf22()
	__ractx._raa8d7f0bdIf26()
	__ractx._raa8d7f0bdIf30()
	__ractx._raa8d7f0bdIf35()
	__ractx._raa8d7f0bdIf40()
	__ractx._raa8d7f0bdIf45()
}

var _raa8d7f0bdReturn = &struct{}{}

type _raa8d7f0bdLoop struct {
	id        int
	breakLoop bool
}

func _raa8d7f0bdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa8d7f0bdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa8d7f0bdReturn {
		panic(value)
	}
}
func _raa8d7f0bdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa8d7f0bdRecoverLoop(id, recover())
	}()
	fn()
	return
}
