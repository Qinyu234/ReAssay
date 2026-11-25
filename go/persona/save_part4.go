package persona

import (
	"fmt"
	"os"
)

func (__ractx *_ra75d5f01Ctx) _ra75d5f01Cond22() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01IfInit23() {
	__ractx.v10 = __ractx.v3.Close()
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Step25() {
	os.Remove(__ractx.v5)
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Then24() {
	__ractx._ra75d5f01Step25()
	{
		__ractx.t2 = fmt.Errorf("persona: failed to close temporary file: %w", __ractx.v10)
		panic(_ra75d5f01Return)
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01If21() {
	__ractx._ra75d5f01IfInit23()
	if __ractx._ra75d5f01Cond22() {
		__ractx._ra75d5f01Then24()
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Cond27() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01IfInit28() {
	__ractx.v11 = os.Rename(__ractx.v5, __ractx.v0)
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Step30() {
	os.Remove(__ractx.v5)
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Then29() {
	__ractx._ra75d5f01Step30()
	{
		__ractx.t2 = fmt.Errorf("persona: failed to replace catalog file: %w", __ractx.v11)
		panic(_ra75d5f01Return)
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01If26() {
	__ractx._ra75d5f01IfInit28()
	if __ractx._ra75d5f01Cond27() {
		__ractx._ra75d5f01Then29()
	}
}
func (__ractx *_ra75d5f01Ctx) execute() {
	__ractx._ra75d5f01Step1()
	__ractx._ra75d5f01If2()
	__ractx._ra75d5f01Step5()
	__ractx._ra75d5f01If6()
	__ractx._ra75d5f01If11()
	__ractx._ra75d5f01If16()
	__ractx._ra75d5f01If21()
	__ractx._ra75d5f01If26()
	{
		__ractx.t2 = nil
		panic(_ra75d5f01Return)
	}
}

var _ra75d5f01Return = &struct{}{}

type _ra75d5f01Loop struct {
	id        int
	breakLoop bool
}

func _ra75d5f01RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra75d5f01RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra75d5f01Return {
		panic(value)
	}
}
func _ra75d5f01RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra75d5f01RecoverLoop(id, recover())
	}()
	fn()
	return
}
