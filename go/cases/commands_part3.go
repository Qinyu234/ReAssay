package cases

import "fmt"

type _raf9c58fdbCtx struct {
	v0     Plan
	v1     Variant
	t2     error
	v3     bool
	v4     bool
	v5     bool
	v6     Command
	defers []func()
	t8     []Command
}

func (__ractx *_raf9c58fdbCtx) _raf9c58fdbStep1() {
	__ractx.v3 = false
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbStep2() {
	__ractx.v4 = false
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbStep3() {
	__ractx.v5 = false
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbRangeValue5() {
	__ractx.t8 = __ractx.v1.Commands
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbStep7() {
	__ractx.v3 = __ractx.v3 || matchesTest(__ractx.v0.Lang, __ractx.v6.Argv)
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbStep8() {
	__ractx.v4 = __ractx.v4 || (__ractx.v0.Lang == LanguageJava && __ractx.v6.Argv[0] == "javac")
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbStep9() {
	__ractx.v5 = __ractx.v5 || (__ractx.v0.Lang == LanguageJava && __ractx.v6.Argv[0] == "java")
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbLoop6() {
	__ractx._raf9c58fdbStep7()
	__ractx._raf9c58fdbStep8()
	__ractx._raf9c58fdbStep9()
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbRange4() {
	__ractx._raf9c58fdbRangeValue5()
	for _, __ractx.v6 = range __ractx.t8 {
		if _raf9c58fdbRunLoop(1, func() {
			__ractx._raf9c58fdbLoop6()
		}) {
			return
		}
	}
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbCond11() bool {
	return __ractx.v0.Lang == LanguageJava
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbCond14() bool {
	return !__ractx.v4 || !__ractx.v5
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbThen15() {
	{
		__ractx.t2 = fmt.Errorf("%s: Java requires javac and java commands", __ractx.v0.ID)
		panic(_raf9c58fdbReturn)
	}
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbIf13() {
	if __ractx._raf9c58fdbCond14() {
		__ractx._raf9c58fdbThen15()
	}
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbThen12() {
	__ractx._raf9c58fdbIf13()
	{
		__ractx.t2 = nil
		panic(_raf9c58fdbReturn)
	}
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbIf10() {
	if __ractx._raf9c58fdbCond11() {
		__ractx._raf9c58fdbThen12()
	}
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbCond17() bool {
	return !__ractx.v3
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbThen18() {
	{
		__ractx.t2 = fmt.Errorf("%s: variant %s has no matching offline test command", __ractx.v0.ID, __ractx.v1.Name)
		panic(_raf9c58fdbReturn)
	}
}
func (__ractx *_raf9c58fdbCtx) _raf9c58fdbIf16() {
	if __ractx._raf9c58fdbCond17() {
		__ractx._raf9c58fdbThen18()
	}
}
