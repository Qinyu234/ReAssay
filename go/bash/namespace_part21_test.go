package bash

import (
	"context"
	"reassay/world"
)

func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step17() {
	_, _, __ractx.v9, __ractx.v10, __ractx.v11 = Run(context.Background(), __ractx.v1, __ractx.v8, __ractx.v6, __ractx.v3)
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Cond19() bool {
	return __ractx.v11 != nil
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step21() {
	__ractx.v0.Fatal(__ractx.v11)
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Then20() {
	__ractx._rac7e6f74Step21()
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74If18() {
	if __ractx._rac7e6f74Cond19() {
		__ractx._rac7e6f74Then20()
	}
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step22() {
	__ractx.v6 = __ractx.v10
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step23() {
	__ractx.v7 = append(__ractx.v7, __ractx.v9...)
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Loop16() {
	__ractx._rac7e6f74Step17()
	__ractx._rac7e6f74If18()
	__ractx._rac7e6f74Step22()
	__ractx._rac7e6f74Step23()
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Range14() {
	__ractx._rac7e6f74RangeValue15()
	for _, __ractx.v8 = range __ractx.t14 {
		if _rac7e6f74RunLoop(1, func() {
			__ractx._rac7e6f74Loop16()
		}) {
			return
		}
	}
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Cond25() bool {
	return len(__ractx.v7) != 1
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step27() {
	__ractx.v0.Fatalf("pairs = %d, want 1", len(__ractx.v7))
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Then26() {
	__ractx._rac7e6f74Step27()
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74If24() {
	if __ractx._rac7e6f74Cond25() {
		__ractx._rac7e6f74Then26()
	}
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Cond29() bool {
	return __ractx.v12 != "d/b.txt"
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74IfInit30() {
	__ractx.v12 = __ractx.v7[0].Forward.Path
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step32() {
	__ractx.v0.Fatalf("chain path = %q, want d/b.txt", __ractx.v12)
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Then31() {
	__ractx._rac7e6f74Step32()
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74If28() {
	__ractx._rac7e6f74IfInit30()
	if __ractx._rac7e6f74Cond29() {
		__ractx._rac7e6f74Then31()
	}
}
func (__ractx *_rac7e6f74Ctx) execute() {
	__ractx._rac7e6f74Step1()
	__ractx._rac7e6f74If2()
	__ractx._rac7e6f74Step7()
	__ractx._rac7e6f74Step8()
	__ractx._rac7e6f74If9()
	__ractx._rac7e6f74Step13()
	{
		__ractx.v7 = *new([]world.Pair)
	}
	__ractx._rac7e6f74Range14()
	__ractx._rac7e6f74If24()
	__ractx._rac7e6f74If28()
}
