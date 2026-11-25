package world

import (
	"errors"
	"io/fs"
	"testing"
)

func TestRedirectAppendRequiresReadablePreImage(t *testing.T) {
	__ractx := &_rae8e8a8f3Ctx{v0: t}
	defer func() {
		value := recover()
		_rae8e8a8f3RecoverReturn(value)
	}()
	defer func() {
		_rae8e8a8f3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae8e8a8f3Ctx struct {
	v0     *testing.T
	v1     *World
	v2     Op
	v3     error
	v4     error
	v5     []string
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2 = Op{Kind: KindRedirectAppend, Path: "missing.txt", Content: []byte("x\n")}
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Cond3() bool {
	return __ractx.v3 == nil
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3IfInit4() {
	__ractx.v3 = __ractx.v2.Apply(__ractx.v1)
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Step6() {
	__ractx.v0.Fatal("append to a missing file succeeded; SEMANTICS 4.2 requires p" +
		" to be readable and rejects a missing file")
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Then5() {
	__ractx._rae8e8a8f3Step6()
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3If2() {
	__ractx._rae8e8a8f3IfInit4()
	if __ractx._rae8e8a8f3Cond3() {
		__ractx._rae8e8a8f3Then5()
		return
	} else {
		__ractx._rae8e8a8f3Else7()
	}
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Cond9() bool {
	return !errors.Is(__ractx.v3, fs.ErrNotExist)
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Step11() {
	__ractx.v0.Fatalf("append to a missing file returned err = %v, want fs.ErrNotExist", __ractx.v3)
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Then10() {
	__ractx._rae8e8a8f3Step11()
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3If8() {
	if __ractx._rae8e8a8f3Cond9() {
		__ractx._rae8e8a8f3Then10()
	}
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Else7() {
	__ractx._rae8e8a8f3If8()
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Cond13() bool {
	return __ractx.v4 == nil
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3IfInit14() {
	_, __ractx.v4 = __ractx.v2.Inverse(__ractx.v1)
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Step16() {
	__ractx.v0.Fatal("computing the inverse of append for a missing file succeeded, want rejection")
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Then15() {
	__ractx._rae8e8a8f3Step16()
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3If12() {
	__ractx._rae8e8a8f3IfInit14()
	if __ractx._rae8e8a8f3Cond13() {
		__ractx._rae8e8a8f3Then15()
	}
}
func (__ractx *_rae8e8a8f3Ctx) _rae8e8a8f3Step17() {
	__ractx.v5, __ractx.v6 = __ractx.v1.List()
}
