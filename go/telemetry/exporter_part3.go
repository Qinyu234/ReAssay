package telemetry

import "fmt"

func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7IfInit7() {
	_, __ractx.v3 = __ractx.v0.file.Write(__ractx.v1)
}
func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7Then8() {
	{
		__ractx.t2 = fmt.Errorf("telemetry: write trace: %w", __ractx.v3)
		panic(_ra6f1e05d7Return)
	}
}
func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7If5() {
	__ractx._ra6f1e05d7IfInit7()
	if __ractx._ra6f1e05d7Cond6() {
		__ractx._ra6f1e05d7Then8()
	}
}
func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7Cond10() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7IfInit11() {
	__ractx.v4 = __ractx.v0.file.Sync()
}
func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7Then12() {
	{
		__ractx.t2 = fmt.Errorf("telemetry: sync trace: %w", __ractx.v4)
		panic(_ra6f1e05d7Return)
	}
}
func (__ractx *_ra6f1e05d7Ctx) _ra6f1e05d7If9() {
	__ractx._ra6f1e05d7IfInit11()
	if __ractx._ra6f1e05d7Cond10() {
		__ractx._ra6f1e05d7Then12()
	}
}
func (__ractx *_ra6f1e05d7Ctx) execute() {
	__ractx._ra6f1e05d7Step1()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra6f1e05d7If2()
	__ractx._ra6f1e05d7If5()
	__ractx._ra6f1e05d7If9()
	{
		__ractx.t2 = nil
		panic(_ra6f1e05d7Return)
	}
}

var _ra6f1e05d7Return = &struct{}{}

type _ra6f1e05d7Loop struct {
	id        int
	breakLoop bool
}

func _ra6f1e05d7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6f1e05d7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6f1e05d7Return {
		panic(value)
	}
}
func _ra6f1e05d7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6f1e05d7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6f1e05d7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6f1e05d7Loop)
	if !_ra6f1e05d7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6f1e05d7LoopMatches(signal _ra6f1e05d7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
