package world

import (
	"strings"
	"testing"
)

func TestSpliceInverseRejectsEmptyInsert(t *testing.T) {
	__ractx := &_rac3970833Ctx{v0: t}
	defer func() {
		value := recover()
		_rac3970833RecoverReturn(value)
	}()
	defer func() {
		_rac3970833RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac3970833Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	defers []func()
}

func (__ractx *_rac3970833Ctx) _rac3970833Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_rac3970833Ctx) _rac3970833Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rac3970833Ctx) _rac3970833IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("p", []byte("abc"))
}
func (__ractx *_rac3970833Ctx) _rac3970833Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rac3970833Ctx) _rac3970833Then5() {
	__ractx._rac3970833Step6()
}
func (__ractx *_rac3970833Ctx) _rac3970833If2() {
	__ractx._rac3970833IfInit4()
	if __ractx._rac3970833Cond3() {
		__ractx._rac3970833Then5()
	}
}
func (__ractx *_rac3970833Ctx) _rac3970833Step7() {
	_, __ractx.v3 = (Op{Kind: KindSplice, Path: "p", Off: 1, Drop: 1}).Inverse(__ractx.v1)
}
func (__ractx *_rac3970833Ctx) _rac3970833Cond9() bool {
	return __ractx.v3 == nil || !strings.Contains(__ractx.v3.Error(), "insert segment is empty")
}
func (__ractx *_rac3970833Ctx) _rac3970833Step11() {
	__ractx.v0.Fatalf("inverse error = %v, want rejection of an empty insertion", __ractx.v3)
}
func (__ractx *_rac3970833Ctx) _rac3970833Then10() {
	__ractx._rac3970833Step11()
}
func (__ractx *_rac3970833Ctx) _rac3970833If8() {
	if __ractx._rac3970833Cond9() {
		__ractx._rac3970833Then10()
	}
}
func (__ractx *_rac3970833Ctx) execute() {
	__ractx._rac3970833Step1()
	__ractx._rac3970833If2()
	__ractx._rac3970833Step7()
	__ractx._rac3970833If8()
}

var _rac3970833Return = &struct{}{}

type _rac3970833Loop struct {
	id        int
	breakLoop bool
}

func _rac3970833RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac3970833RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac3970833Return {
		panic(value)
	}
}
