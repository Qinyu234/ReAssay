package world

import (
	"encoding/json"
	"fmt"
	"os"
)

type _ra150543aeCtx struct {
	v0     *Chain
	t1     Interrupt
	t2     bool
	t3     error
	v4     []byte
	v5     error
	v6     Interrupt
	v7     error
	defers []func()
}

func (__ractx *_ra150543aeCtx) _ra150543aeStep1() {
	__ractx.v4, __ractx.v5 = os.ReadFile(__ractx.v0.pendingPath())
}
func (__ractx *_ra150543aeCtx) _ra150543aeCond3() bool {
	return os.IsNotExist(__ractx.v5)
}
func (__ractx *_ra150543aeCtx) _ra150543aeThen4() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = Interrupt{}, false, nil
		panic(_ra150543aeReturn)
	}
}
func (__ractx *_ra150543aeCtx) _ra150543aeIf2() {
	if __ractx._ra150543aeCond3() {
		__ractx._ra150543aeThen4()
	}
}
func (__ractx *_ra150543aeCtx) _ra150543aeCond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra150543aeCtx) _ra150543aeThen7() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = Interrupt{}, false, __ractx.v5
		panic(_ra150543aeReturn)
	}
}
func (__ractx *_ra150543aeCtx) _ra150543aeIf5() {
	if __ractx._ra150543aeCond6() {
		__ractx._ra150543aeThen7()
	}
}
func (__ractx *_ra150543aeCtx) _ra150543aeCond9() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra150543aeCtx) _ra150543aeIfInit10() {
	__ractx.v7 = json.Unmarshal(__ractx.v4, &__ractx.v6)
}
func (__ractx *_ra150543aeCtx) _ra150543aeThen11() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = Interrupt{}, false, fmt.Errorf("pending.json: %w", __ractx.v7)
		panic(_ra150543aeReturn)
	}
}
func (__ractx *_ra150543aeCtx) _ra150543aeIf8() {
	__ractx._ra150543aeIfInit10()
	if __ractx._ra150543aeCond9() {
		__ractx._ra150543aeThen11()
	}
}
func (__ractx *_ra150543aeCtx) execute() {
	__ractx._ra150543aeStep1()
	__ractx._ra150543aeIf2()
	__ractx._ra150543aeIf5()
	{
		__ractx.v6 = *new(Interrupt)
	}
	__ractx._ra150543aeIf8()
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = __ractx.v6, true, nil
		panic(_ra150543aeReturn)
	}
}

var _ra150543aeReturn = &struct{}{}

type _ra150543aeLoop struct {
	id        int
	breakLoop bool
}

func _ra150543aeRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra150543aeRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra150543aeReturn {
		panic(value)
	}
}
