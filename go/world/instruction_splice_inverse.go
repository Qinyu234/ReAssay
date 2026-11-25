package world

import (
	"errors"
	"fmt"
)

func (o Op) inverseSplice(prior []byte) (result1 Op, result2 error) {
	__ractx := &_raafe698c3Ctx{v0: o, v1: prior}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_raafe698c3RecoverReturn(value)
	}()
	defer func() {
		_raafe698c3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raafe698c3Ctx struct {
	v0     Op
	v1     []byte
	t2     Op
	t3     error
	v4     uint64
	v5     []byte
	defers []func()
}

func (__ractx *_raafe698c3Ctx) _raafe698c3Step1() {
	__ractx.v4 = uint64(len(__ractx.v1))
}
func (__ractx *_raafe698c3Ctx) _raafe698c3Cond3() bool {
	return __ractx.v0.Off > __ractx.v4 || __ractx.v0.Drop > __ractx.v4-__ractx.v0.Off
}
func (__ractx *_raafe698c3Ctx) _raafe698c3Then4() {
	{
		__ractx.t2, __ractx.t3 = Op{},
			fmt.Errorf("slice [%d,%d) out of bounds: the pre-image is only %d bytes",
				__ractx.v0.Off, __ractx.v0.Off+__ractx.v0.Drop, __ractx.v4)
		panic(_raafe698c3Return)
	}
}
func (__ractx *_raafe698c3Ctx) _raafe698c3If2() {
	if __ractx._raafe698c3Cond3() {
		__ractx._raafe698c3Then4()
	}
}
func (__ractx *_raafe698c3Ctx) _raafe698c3Step5() {
	__ractx.v5 = append([]byte(nil), __ractx.v1[__ractx.v0.Off:__ractx.v0.Off+__ractx.v0.Drop]...)
}
func (__ractx *_raafe698c3Ctx) _raafe698c3Cond7() bool {
	return len(__ractx.v0.Content) == 0
}
func (__ractx *_raafe698c3Ctx) _raafe698c3Then8() {
	{
		__ractx.t2, __ractx.t3 = Op{},
			errors.New("insert segment is empty; cannot locate the inverse by conten"+
				"t; the caller must include the neighbouring bytes in the sli"+"ce")
		panic(_raafe698c3Return)
	}
}
func (__ractx *_raafe698c3Ctx) _raafe698c3If6() {
	if __ractx._raafe698c3Cond7() {
		__ractx._raafe698c3Then8()
	}
}
func (__ractx *_raafe698c3Ctx) execute() {
	__ractx._raafe698c3Step1()
	__ractx._raafe698c3If2()
	__ractx._raafe698c3Step5()
	__ractx._raafe698c3If6()
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindSpliceRestore,
			Path: __ractx.v0.Path, Pre: __ractx.v5, Post: append([]byte(nil),
				__ractx.v0.Content...), Off: __ractx.v0.Off, Hint: __ractx.v0.Off}, nil
		panic(_raafe698c3Return)
	}
}

var _raafe698c3Return = &struct{}{}

type _raafe698c3Loop struct {
	id        int
	breakLoop bool
}

func _raafe698c3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raafe698c3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raafe698c3Return {
		panic(value)
	}
}
