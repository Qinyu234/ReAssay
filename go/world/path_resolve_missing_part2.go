package world

import "os"

func (__ractx *_ra3866b402Ctx) _ra3866b402If12() {
	if __ractx._ra3866b402Cond13() {
		__ractx._ra3866b402Then14()
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Cond16() bool {
	return !__ractx.v5
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Then17() {
	{
		__ractx.t7, __ractx.t8, __ractx.t9 = "", false, __ractx.v6
		panic(_ra3866b402Return)
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402If15() {
	if __ractx._ra3866b402Cond16() {
		__ractx._ra3866b402Then17()
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Cond19() bool {
	return __ractx.v14 != nil
}
func (__ractx *_ra3866b402Ctx) _ra3866b402IfInit20() {
	__ractx.v14 = os.Mkdir(__ractx.v2, 0o755)
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Then21() {
	{
		__ractx.t7, __ractx.t8, __ractx.t9 = "", false, __ractx.v14
		panic(_ra3866b402Return)
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402If18() {
	__ractx._ra3866b402IfInit20()
	if __ractx._ra3866b402Cond19() {
		__ractx._ra3866b402Then21()
	}
}
func (__ractx *_ra3866b402Ctx) _ra3866b402Step22() {
	__ractx.v0.invalidateNames()
}
func (__ractx *_ra3866b402Ctx) execute() {
	__ractx._ra3866b402Step1()
	__ractx._ra3866b402If2()
	__ractx._ra3866b402Step5()
	__ractx._ra3866b402If6()
	__ractx._ra3866b402If9()
	__ractx._ra3866b402If12()
	__ractx._ra3866b402If15()
	__ractx._ra3866b402If18()
	__ractx._ra3866b402Step22()
	{
		__ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v2, false, nil
		panic(_ra3866b402Return)
	}
}

var _ra3866b402Return = &struct{}{}

type _ra3866b402Loop struct {
	id        int
	breakLoop bool
}

func _ra3866b402RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3866b402RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3866b402Return {
		panic(value)
	}
}
func _ra3866b402RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3866b402RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3866b402RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3866b402Loop)
	if !_ra3866b402LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
