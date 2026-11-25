package world

import (
	"errors"
	"testing"
)

func TestRmUndoWithoutHiddenPreImage(t *testing.T) {
	w := tempWorld(t)
	err := Op{Kind: KindRmUndo, Path: "a.txt"}.Apply(w)
	if err == nil {
		t.Fatal("rm_undo on a visible file succeeded")
	}
	if !errors.Is(err, ErrUnverifiedRmUndo) {
		t.Fatalf("rm_undo error = %v, want ErrUnverifiedRmUndo", err)
	}
}
func TestRmUndoAfterPathRecreated(t *testing.T) {
	__ractx := &_rad9082d77Ctx{v0: t}
	defer func() {
		value := recover()
		_rad9082d77RecoverReturn(value)
	}()
	defer func() {
		_rad9082d77RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad9082d77Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     Op
	v4     Op
	v5     error
	v6     error
	v7     error
	v8     error
	v9     []byte
	defers []func()
}

func (__ractx *_rad9082d77Ctx) _rad9082d77Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rad9082d77Ctx) _rad9082d77IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("p", []byte("original\n"))
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Then5() {
	__ractx._rad9082d77Step6()
}
func (__ractx *_rad9082d77Ctx) _rad9082d77If2() {
	__ractx._rad9082d77IfInit4()
	if __ractx._rad9082d77Cond3() {
		__ractx._rad9082d77Then5()
	}
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Step7() {
	__ractx.v3 = Op{Kind: KindRm, Path: "p"}
	__ractx.v4, __ractx.v5 = __ractx.v3.Inverse(__ractx.v1)
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Step11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Then10() {
	__ractx._rad9082d77Step11()
}
func (__ractx *_rad9082d77Ctx) _rad9082d77If8() {
	if __ractx._rad9082d77Cond9() {
		__ractx._rad9082d77Then10()
	}
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Cond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rad9082d77Ctx) _rad9082d77IfInit14() {
	__ractx.v6 = __ractx.v3.Apply(__ractx.v1)
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Step16() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rad9082d77Ctx) _rad9082d77Then15() {
	__ractx._rad9082d77Step16()
}
