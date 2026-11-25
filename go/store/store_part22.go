package store

import (
	"database/sql"
	"fmt"
)

func (__ractx *_raab43bfdcCtx) _raab43bfdcStep2() {
	__ractx.v5, __ractx.v6 = scanSession(__ractx.v0, __ractx.v4)
}
func (__ractx *_raab43bfdcCtx) _raab43bfdcCond4() bool {
	return __ractx.v6 == sql.ErrNoRows
}
func (__ractx *_raab43bfdcCtx) _raab43bfdcThen5() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("no session named %s", __ractx.v1)
		panic(_raab43bfdcReturn)
	}
}
func (__ractx *_raab43bfdcCtx) _raab43bfdcIf3() {
	if __ractx._raab43bfdcCond4() {
		__ractx._raab43bfdcThen5()
	}
}
func (__ractx *_raab43bfdcCtx) _raab43bfdcCond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raab43bfdcCtx) _raab43bfdcThen8() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v6
		panic(_raab43bfdcReturn)
	}
}
func (__ractx *_raab43bfdcCtx) _raab43bfdcIf6() {
	if __ractx._raab43bfdcCond7() {
		__ractx._raab43bfdcThen8()
	}
}
func (__ractx *_raab43bfdcCtx) _raab43bfdcCond10() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raab43bfdcCtx) _raab43bfdcIfInit11() {
	__ractx.v7 = __ractx.v0.loadEvents(__ractx.v5)
}
func (__ractx *_raab43bfdcCtx) _raab43bfdcThen12() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v7
		panic(_raab43bfdcReturn)
	}
}
func (__ractx *_raab43bfdcCtx) _raab43bfdcIf9() {
	__ractx._raab43bfdcIfInit11()
	if __ractx._raab43bfdcCond10() {
		__ractx._raab43bfdcThen12()
	}
}
func (__ractx *_raab43bfdcCtx) execute() {
	__ractx._raab43bfdcStep1()
	__ractx._raab43bfdcStep2()
	__ractx._raab43bfdcIf3()
	__ractx._raab43bfdcIf6()
	__ractx._raab43bfdcIf9()
	{
		__ractx.t2, __ractx.t3 = __ractx.v5, nil
		panic(_raab43bfdcReturn)
	}
}

var _raab43bfdcReturn = &struct{}{}

type _raab43bfdcLoop struct {
	id        int
	breakLoop bool
}

func _raab43bfdcRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raab43bfdcRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raab43bfdcReturn {
		panic(value)
	}
}
func _raab43bfdcRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raab43bfdcRecoverLoop(id, recover())
	}()
	fn()
	return
}
