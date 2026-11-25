package world

import "os"

func (__ractx *_rae64cb89bCtx) _rae64cb89bIf7() {
	__ractx._rae64cb89bIfInit9()
	if __ractx._rae64cb89bCond8() {
		__ractx._rae64cb89bThen10()
	}
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bStep12() {
	__ractx.v8, __ractx.v9 = __ractx.v1.List()
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bCond14() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bStep16() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bThen15() {
	__ractx._rae64cb89bStep16()
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bIf13() {
	if __ractx._rae64cb89bCond14() {
		__ractx._rae64cb89bThen15()
	}
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bRangeValue18() {
	__ractx.t12 = __ractx.v8
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bCond21() bool {
	return __ractx.v10 == "file-link.txt"
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bStep23() {
	__ractx.v0.Fatalf("file symlink leaked into List: %v", __ractx.v8)
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bThen22() {
	__ractx._rae64cb89bStep23()
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bIf20() {
	if __ractx._rae64cb89bCond21() {
		__ractx._rae64cb89bThen22()
	}
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bLoop19() {
	__ractx._rae64cb89bIf20()
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bRange17() {
	__ractx._rae64cb89bRangeValue18()
	for _, __ractx.v10 = range __ractx.t12 {
		if _rae64cb89bRunLoop(1, func() {
			__ractx._rae64cb89bLoop19()
		}) {
			return
		}
	}
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bThen6() {
	{
		deferFn := os.Remove
		var deferArg0 string = __ractx.v4
		__ractx.defers = append(__ractx.defers, func() {
			deferFn(deferArg0)
		})
	}
	__ractx._rae64cb89bIf7()
	__ractx._rae64cb89bStep12()
	__ractx._rae64cb89bIf13()
	__ractx._rae64cb89bRange17()
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bIf3() {
	__ractx._rae64cb89bIfInit5()
	if __ractx._rae64cb89bCond4() {
		__ractx._rae64cb89bThen6()
		return
	} else {
		__ractx._rae64cb89bElse24()
	}
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bStep25() {
	__ractx.v0.Logf("file symlink not created (expected without developer mode/admin): %s", __ractx.v5)
}
func (__ractx *_rae64cb89bCtx) _rae64cb89bElse24() {
	__ractx._rae64cb89bStep25()
}
func (__ractx *_rae64cb89bCtx) execute() {
	__ractx._rae64cb89bStep1()
	__ractx._rae64cb89bStep2()
	__ractx._rae64cb89bIf3()
}
