package main

import (
	"reassay/store"
	"strings"
)

func (__ractx *_ra141cbdebCtx) _ra141cbdebThen7() {
	__ractx._ra141cbdebStep8()
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebIf5() {
	if __ractx._ra141cbdebCond6() {
		__ractx._ra141cbdebThen7()
	}
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebStep9() {
	__ractx.v8, __ractx.v9, __ractx.v7 = __ractx.v2.Interrupted()
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebCond11() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebStep13() {
	fail("cannot read interrupt marker: " + __ractx.v7.Error())
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebThen12() {
	__ractx._ra141cbdebStep13()
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebIf10() {
	if __ractx._ra141cbdebCond11() {
		__ractx._ra141cbdebThen12()
	}
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebStep14() {
	__ractx.v10 = strings.Join(notices(__ractx.v5, __ractx.v6, __ractx.v1.LastFsSeq(), __ractx.v8, __ractx.v9), "\n")
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebCond16() bool {
	return __ractx.v10 != ""
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebCond19() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebIfInit20() {
	__ractx.v11 = __ractx.v1.Append(store.Event{Type: "notice", Dir: "out", Content: __ractx.v10})
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebStep22() {
	fail("cannot write to session: " + __ractx.v11.Error())
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebThen21() {
	__ractx._ra141cbdebStep22()
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebIf18() {
	__ractx._ra141cbdebIfInit20()
	if __ractx._ra141cbdebCond19() {
		__ractx._ra141cbdebThen21()
	}
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebStep23() {
	*__ractx.v3 = "[environment] " + __ractx.v10 + "\n\n" + *__ractx.v3
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebThen17() {
	__ractx._ra141cbdebIf18()
	__ractx._ra141cbdebStep23()
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebIf15() {
	if __ractx._ra141cbdebCond16() {
		__ractx._ra141cbdebThen17()
	}
}
func (__ractx *_ra141cbdebCtx) execute() {
	__ractx._ra141cbdebIf1()
	__ractx._ra141cbdebStep4()
	__ractx._ra141cbdebIf5()
	__ractx._ra141cbdebStep9()
	__ractx._ra141cbdebIf10()
	__ractx._ra141cbdebStep14()
	__ractx._ra141cbdebIf15()
	{
		__ractx.t4 = __ractx.v10
		panic(_ra141cbdebReturn)
	}
}

var _ra141cbdebReturn = &struct{}{}

type _ra141cbdebLoop struct {
	id        int
	breakLoop bool
}

func _ra141cbdebRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
