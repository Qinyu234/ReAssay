package main

import "reassay/world"

func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2If2() {
	if __ractx._ra2af0bad2Cond3() {
		__ractx._ra2af0bad2Then4()
	}
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step6() {
	__ractx.v4, __ractx.v3 = world.OpenChain(__ractx.v2.State())
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Then9() {
	__ractx._ra2af0bad2Step10()
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2If7() {
	if __ractx._ra2af0bad2Cond8() {
		__ractx._ra2af0bad2Then9()
	}
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step11() {
	appendWrite(appendWriteArgs{t: __ractx.v0, w: __ractx.v2, chain: __ractx.v4, path: "a.txt", content: "a", group: "g1"})
	appendWrite(appendWriteArgs{t: __ractx.v0, w: __ractx.v2, chain: __ractx.v4, path: "b.txt", content: "b", group: "g1"})
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Cond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2IfInit14() {
	_, __ractx.v5 = __ractx.v4.UndoN(__ractx.v2, 1)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Then15() {
	__ractx._ra2af0bad2Step16()
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2If12() {
	__ractx._ra2af0bad2IfInit14()
	if __ractx._ra2af0bad2Cond13() {
		__ractx._ra2af0bad2Then15()
	}
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Cond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2IfInit19() {
	_, __ractx.v6 = __ractx.v4.UndoN(__ractx.v2, 1)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step21() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Then20() {
	__ractx._ra2af0bad2Step21()
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2If17() {
	__ractx._ra2af0bad2IfInit19()
	if __ractx._ra2af0bad2Cond18() {
		__ractx._ra2af0bad2Then20()
	}
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step22() {
	__ractx.v7, __ractx.v3 = __ractx.v4.Records()
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Cond24() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Step26() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2Then25() {
	__ractx._ra2af0bad2Step26()
}
func (__ractx *_ra2af0bad2Ctx) _ra2af0bad2If23() {
	if __ractx._ra2af0bad2Cond24() {
		__ractx._ra2af0bad2Then25()
	}
}
