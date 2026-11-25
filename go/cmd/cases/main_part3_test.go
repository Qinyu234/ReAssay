package main

import (
	"bytes"
	"encoding/json"
)

func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Then5() {
	__ractx._raa8b27ed6Step6()
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6If3() {
	if __ractx._raa8b27ed6Cond4() {
		__ractx._raa8b27ed6Then5()
	}
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Cond8() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6IfInit9() {
	__ractx.v5 = json.Unmarshal(__ractx.v1.Bytes(), &__ractx.v4)
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Step11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Then10() {
	__ractx._raa8b27ed6Step11()
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6If7() {
	__ractx._raa8b27ed6IfInit9()
	if __ractx._raa8b27ed6Cond8() {
		__ractx._raa8b27ed6Then10()
	}
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Cond13() bool {
	return _raAny(func() bool {
		return len(__ractx.v4) != 1
	}, func() bool {
		return __ractx.v4[0].ID != "rust-wal-mvcc"
	}, func() bool {
		return __ractx.v4[0].Status != "validated"
	})
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Step15() {
	__ractx.v0.Fatalf("unexpected results: %+v", __ractx.v4)
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Then14() {
	__ractx._raa8b27ed6Step15()
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6If12() {
	if __ractx._raa8b27ed6Cond13() {
		__ractx._raa8b27ed6Then14()
	}
}
func (__ractx *_raa8b27ed6Ctx) execute() {
	__ractx._raa8b27ed6Step1()
	{
		__ractx.v1 = *new(bytes.Buffer)
	}
	{
		__ractx.v2 = *new(bytes.Buffer)
	}
	__ractx._raa8b27ed6Step2()
	__ractx._raa8b27ed6If3()
	{
		__ractx.v4 = *new([]outcome)
	}
	__ractx._raa8b27ed6If7()
	__ractx._raa8b27ed6If12()
}

var _raa8b27ed6Return = &struct{}{}

type _raa8b27ed6Loop struct {
	id        int
	breakLoop bool
}

func _raa8b27ed6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa8b27ed6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa8b27ed6Return {
		panic(value)
	}
}
func _raa8b27ed6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa8b27ed6RecoverLoop(id, recover())
	}()
	fn()
	return
}
