package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFingerprintDistinguishesEmptyDirFromEmptyFile(t *testing.T) {
	__ractx := &_ra75ea7a82Ctx{v0: t}
	defer func() {
		value := recover()
		_ra75ea7a82RecoverReturn(value)
	}()
	defer func() {
		_ra75ea7a82RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra75ea7a82Ctx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     error
	v4     string
	v5     error
	v6     error
	v7     string
	defers []func()
}

func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2 = filepath.Join(__ractx.v1.State(), "slot")
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82IfInit4() {
	__ractx.v3 = os.Mkdir(__ractx.v2, 0o755)
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Then5() {
	__ractx._ra75ea7a82Step6()
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82If2() {
	__ractx._ra75ea7a82IfInit4()
	if __ractx._ra75ea7a82Cond3() {
		__ractx._ra75ea7a82Then5()
	}
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Step7() {
	__ractx.v4 = fingerprintNow(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82IfInit10() {
	__ractx.v5 = os.Remove(__ractx.v2)
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Step12() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Then11() {
	__ractx._ra75ea7a82Step12()
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82If8() {
	__ractx._ra75ea7a82IfInit10()
	if __ractx._ra75ea7a82Cond9() {
		__ractx._ra75ea7a82Then11()
	}
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Cond14() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82IfInit15() {
	__ractx.v6 = os.WriteFile(__ractx.v2, nil, 0o644)
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Step17() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82Then16() {
	__ractx._ra75ea7a82Step17()
}
func (__ractx *_ra75ea7a82Ctx) _ra75ea7a82If13() {
	__ractx._ra75ea7a82IfInit15()
	if __ractx._ra75ea7a82Cond14() {
		__ractx._ra75ea7a82Then16()
	}
}
