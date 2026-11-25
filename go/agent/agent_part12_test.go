package agent

import (
	"os"
	"strings"
)

func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceIf3() {
	if __ractx._ra8bdea3ceCond4() {
		__ractx._ra8bdea3ceThen5()
	}
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceCond8() bool {
	return __ractx.v3 > maxLines+1
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceIfInit9() {
	__ractx.v3 = strings.Count(__ractx.v2.Output, "\n")
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceStep11() {
	__ractx.v0.Fatalf("kept %d lines, over the limit", __ractx.v3)
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceThen10() {
	__ractx._ra8bdea3ceStep11()
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceIf7() {
	__ractx._ra8bdea3ceIfInit9()
	if __ractx._ra8bdea3ceCond8() {
		__ractx._ra8bdea3ceThen10()
	}
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceStep12() {
	__ractx.v4, __ractx.v5 = os.ReadFile(__ractx.v2.FullPath)
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceCond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceStep16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceThen15() {
	__ractx._ra8bdea3ceStep16()
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceIf13() {
	if __ractx._ra8bdea3ceCond14() {
		__ractx._ra8bdea3ceThen15()
	}
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceCond18() bool {
	return len(__ractx.v4) != len(__ractx.v1)
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceStep20() {
	__ractx.v0.Fatalf("full text was not saved completely: %d / %d", len(__ractx.v4), len(__ractx.v1))
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceThen19() {
	__ractx._ra8bdea3ceStep20()
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceIf17() {
	if __ractx._ra8bdea3ceCond18() {
		__ractx._ra8bdea3ceThen19()
	}
}
func (__ractx *_ra8bdea3ceCtx) _ra8bdea3ceStep21() {
	__ractx.v0.Cleanup(func() {
		os.Remove(__ractx.v2.FullPath)
	})
}
func (__ractx *_ra8bdea3ceCtx) execute() {
	__ractx._ra8bdea3ceStep1()
	__ractx._ra8bdea3ceStep2()
	__ractx._ra8bdea3ceIf3()
	__ractx._ra8bdea3ceIf7()
	__ractx._ra8bdea3ceStep12()
	__ractx._ra8bdea3ceIf13()
	__ractx._ra8bdea3ceIf17()
	__ractx._ra8bdea3ceStep21()
}

var _ra8bdea3ceReturn = &struct{}{}

type _ra8bdea3ceLoop struct {
	id        int
	breakLoop bool
}

func _ra8bdea3ceRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
