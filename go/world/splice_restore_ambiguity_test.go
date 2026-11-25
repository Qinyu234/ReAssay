package world

import (
	"strings"
	"testing"
)

func TestSpliceRestoreRejectsAmbiguousContent(t *testing.T) {
	__ractx := &_rabcb33a83Ctx{v0: t}
	defer func() {
		value := recover()
		_rabcb33a83RecoverReturn(value)
	}()
	defer func() {
		_rabcb33a83RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rabcb33a83Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     Op
	v4     error
	v5     []byte
	v6     error
	v7     error
	v8     error
	v9     Op
	v10    error
	defers []func()
}

func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("p", []byte("ab--ab"))
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then5() {
	__ractx._rabcb33a83Step6()
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83If2() {
	__ractx._rabcb33a83IfInit4()
	if __ractx._rabcb33a83Cond3() {
		__ractx._rabcb33a83Then5()
	}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step7() {
	__ractx.v3 = Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("Z"), Post: []byte("ab"), Off: 2, Hint: 99}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond9() bool {
	return __ractx.v4 == nil || !strings.Contains(__ractx.v4.Error(), "refusing to guess")
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83IfInit10() {
	__ractx.v4 = __ractx.v3.Apply(__ractx.v1)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step12() {
	__ractx.v0.Fatalf("apply error = %v, want an ambiguity error", __ractx.v4)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then11() {
	__ractx._rabcb33a83Step12()
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83If8() {
	__ractx._rabcb33a83IfInit10()
	if __ractx._rabcb33a83Cond9() {
		__ractx._rabcb33a83Then11()
	}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step13() {
	__ractx.v5, __ractx.v6 = __ractx.v1.ReadBytes("p")
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond15() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step17() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then16() {
	__ractx._rabcb33a83Step17()
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83If14() {
	if __ractx._rabcb33a83Cond15() {
		__ractx._rabcb33a83Then16()
	}
}
