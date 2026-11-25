package world

import (
	"bytes"
	"os"
	"path/filepath"
)

func (__ractx *_ra7e690e04Ctx) _ra7e690e04Cond5() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04IfInit6() {
	__ractx.v5 = os.MkdirAll(filepath.Dir(__ractx.v4), 0o755)
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Step8() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Then7() {
	__ractx._ra7e690e04Step8()
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04If4() {
	__ractx._ra7e690e04IfInit6()
	if __ractx._ra7e690e04Cond5() {
		__ractx._ra7e690e04Then7()
	}
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Cond10() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04IfInit11() {
	__ractx.v6 = os.WriteFile(__ractx.v4, __ractx.v2, 0o644)
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Step13() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Then12() {
	__ractx._ra7e690e04Step13()
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04If9() {
	__ractx._ra7e690e04IfInit11()
	if __ractx._ra7e690e04Cond10() {
		__ractx._ra7e690e04Then12()
	}
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Step14() {
	__ractx.v7, __ractx.v8, __ractx.v9 = __ractx.v1.objects.get(__ractx.v3)
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Cond16() bool {
	return _raAny(func() bool {
		return __ractx.v9 != nil
	}, func() bool {
		return !__ractx.v8
	}, func() bool {
		return !bytes.Equal(__ractx.v7, __ractx.v2)
	})
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Step18() {
	__ractx.v0.Fatalf("legacy-format blob starting with the magic cannot be read ba"+"ck: got=%q ok=%v err=%v",
		__ractx.v7, __ractx.v8, __ractx.v9)
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04Then17() {
	__ractx._ra7e690e04Step18()
}
func (__ractx *_ra7e690e04Ctx) _ra7e690e04If15() {
	if __ractx._ra7e690e04Cond16() {
		__ractx._ra7e690e04Then17()
	}
}
func (__ractx *_ra7e690e04Ctx) execute() {
	__ractx._ra7e690e04Step1()
	__ractx._ra7e690e04Step2()
	__ractx._ra7e690e04Step3()
	__ractx._ra7e690e04If4()
	__ractx._ra7e690e04If9()
	__ractx._ra7e690e04Step14()
	__ractx._ra7e690e04If15()
}

var _ra7e690e04Return = &struct{}{}

type _ra7e690e04Loop struct {
	id        int
	breakLoop bool
}

func _ra7e690e04RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7e690e04RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7e690e04Return {
		panic(value)
	}
}
