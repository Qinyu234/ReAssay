package modelserver_test

import "reassay/modelserver"

func (__ractx *_ra6af25edcCtx) _ra6af25edcStep85() {
	__ractx.v0.Fatalf("the ledger did not record the configuration binding: %+v", __ractx.v20)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen84() {
	__ractx._ra6af25edcStep85()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf82() {
	if __ractx._ra6af25edcCond83() {
		__ractx._ra6af25edcThen84()
	}
}
func (__ractx *_ra6af25edcCtx) execute() {
	__ractx._ra6af25edcStep1()
	__ractx._ra6af25edcStep2()
	__ractx._ra6af25edcStep3()
	__ractx._ra6af25edcStep4()
	__ractx._ra6af25edcStep5()
	__ractx._ra6af25edcStep6()
	__ractx._ra6af25edcStep7()
	__ractx._ra6af25edcIf8()
	{
		__ractx.v13 = *new(modelserver.ChatResponse)
	}
	__ractx._ra6af25edcIf12()
	__ractx._ra6af25edcIf17()
	__ractx._ra6af25edcIf21()
	__ractx._ra6af25edcIf25()
	__ractx._ra6af25edcStep29()
	__ractx._ra6af25edcIf30()
	__ractx._ra6af25edcIf34()
	__ractx._ra6af25edcIf38()
	__ractx._ra6af25edcIf42()
	__ractx._ra6af25edcStep46()
	__ractx._ra6af25edcIf47()
	{
		__ractx.v16 = *new(modelserver.ChatResponse)
	}
	__ractx._ra6af25edcIf51()
	__ractx._ra6af25edcIf56()
	__ractx._ra6af25edcIf60()
	__ractx._ra6af25edcIf64()
	__ractx._ra6af25edcIf68()
	__ractx._ra6af25edcStep72()
	__ractx._ra6af25edcIf73()
	{
		__ractx.v20 = *new(modelserver.UsageLine)
	}
	__ractx._ra6af25edcIf77()
	__ractx._ra6af25edcIf82()
}

var _ra6af25edcReturn = &struct{}{}

type _ra6af25edcLoop struct {
	id        int
	breakLoop bool
}

func _ra6af25edcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6af25edcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6af25edcReturn {
		panic(value)
	}
}
func _ra6af25edcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6af25edcRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6af25edcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6af25edcLoop)
	if !_ra6af25edcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6af25edcLoopMatches(signal _ra6af25edcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6af25edcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
