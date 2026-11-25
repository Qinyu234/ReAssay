package bash

import "fmt"

func (__ractx *_ra59d10e7cCtx) _ra59d10e7cThen5() {
	__ractx._ra59d10e7cStep6()
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cIf3() {
	if __ractx._ra59d10e7cCond4() {
		__ractx._ra59d10e7cThen5()
		return
	} else {
		__ractx._ra59d10e7cElse7()
	}
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep8() {
	__ractx.v4.WriteString("Changed files:\n")
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cRangeValue10() {
	__ractx.t10 = __ractx.v3
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cCond13() bool {
	return __ractx.v5 == 10
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep15() {
	fmt.Fprintf(&__ractx.v4, "  ... (and %d more)\n", len(__ractx.v3)-10)
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cThen14() {
	__ractx._ra59d10e7cStep15()
	panic(_ra59d10e7cLoop{id: 1, breakLoop: true})
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cIf12() {
	if __ractx._ra59d10e7cCond13() {
		__ractx._ra59d10e7cThen14()
	}
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep16() {
	fmt.Fprintf(&__ractx.v4, "  .reassay/%s\n", __ractx.v6)
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cLoop11() {
	__ractx._ra59d10e7cIf12()
	__ractx._ra59d10e7cStep16()
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cRange9() {
	__ractx._ra59d10e7cRangeValue10()
	for __ractx.v5, __ractx.v6 = range __ractx.t10 {
		if _ra59d10e7cRunLoop(1, func() {
			__ractx._ra59d10e7cLoop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cElse7() {
	__ractx._ra59d10e7cStep8()
	__ractx._ra59d10e7cRange9()
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep17() {
	__ractx.v4.WriteString("\nWhy this is dangerous: .reassay/ is the root of reversibili" +
		"ty - chain.jsonl records the inverse of every command, hidde" +
		"n/ stores the old bytes moved away by rm, and objects/ store" +
		"s preimages. If an external program (or a subprocess it star" +
		"ted) changes the bytes here, the recorded inverses no longer" +
		" match the real world: undo would restore the wrong content," + " or write in bytes from outside the world.\n")
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep18() {
	__ractx.v7 = false
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cRangeValue20() {
	__ractx.t11 = __ractx.v3
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cCond23() bool {
	return __ractx.v8 == "chain.jsonl"
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cStep25() {
	__ractx.v7 = true
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cThen24() {
	__ractx._ra59d10e7cStep25()
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cIf22() {
	if __ractx._ra59d10e7cCond23() {
		__ractx._ra59d10e7cThen24()
	}
}
func (__ractx *_ra59d10e7cCtx) _ra59d10e7cLoop21() {
	__ractx._ra59d10e7cIf22()
}
