package world

import "testing"

func TestRedirectAppendOntoEmptyFile(t *testing.T) {
	__ractx := &_ra88d796a8Ctx{v0: t}
	defer func() {
		value := recover()
		_ra88d796a8RecoverReturn(value)
	}()
	defer func() {
		_ra88d796a8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra88d796a8Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     Op
	v4     Op
	v5     error
	v6     error
	v7     []byte
	v8     error
	defers []func()
}

func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("empty.txt", nil)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Then5() {
	__ractx._ra88d796a8Step6()
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8If2() {
	__ractx._ra88d796a8IfInit4()
	if __ractx._ra88d796a8Cond3() {
		__ractx._ra88d796a8Then5()
	}
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step7() {
	__ractx.v3 = Op{Kind: KindRedirectAppend, Path: "empty.txt", Content: []byte("first\n")}
	__ractx.v4, __ractx.v5 = __ractx.v3.Inverse(__ractx.v1)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step11() {
	__ractx.v0.Fatalf("inverse: %v", __ractx.v5)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Then10() {
	__ractx._ra88d796a8Step11()
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8If8() {
	if __ractx._ra88d796a8Cond9() {
		__ractx._ra88d796a8Then10()
	}
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Cond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8IfInit14() {
	__ractx.v6 = __ractx.v3.Apply(__ractx.v1)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step16() {
	__ractx.v0.Fatalf("apply: %v", __ractx.v6)
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Then15() {
	__ractx._ra88d796a8Step16()
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8If12() {
	__ractx._ra88d796a8IfInit14()
	if __ractx._ra88d796a8Cond13() {
		__ractx._ra88d796a8Then15()
	}
}
func (__ractx *_ra88d796a8Ctx) _ra88d796a8Step17() {
	__ractx.v7, __ractx.v5 = __ractx.v1.ReadBytes("empty.txt")
}
