package codemode

import (
	"errors"
	"fmt"
	"reassay/bash"
)

func (p *Program) Parse() (result1 *bash.Script, result2 error) {
	__ractx := &_ra5a46ecb8Ctx{v0: p}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra5a46ecb8RecoverReturn(value)
	}()
	defer func() {
		_ra5a46ecb8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5a46ecb8Ctx struct {
	v0     *Program
	t1     *bash.Script
	t2     error
	v3     *bash.Script
	v4     error
	v5     error
	defers []func()
}

func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8Cond2() bool {
	return __ractx.v0 == nil
}
func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8Then3() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("codemode: program is nil")
		panic(_ra5a46ecb8Return)
	}
}
func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8If1() {
	if __ractx._ra5a46ecb8Cond2() {
		__ractx._ra5a46ecb8Then3()
	}
}
func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8Step4() {
	__ractx.v3, __ractx.v4 = bash.ParseScript(__ractx.v0.source)
}
func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8Cond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8Then7() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("codemode: parse: %w", __ractx.v4)
		panic(_ra5a46ecb8Return)
	}
}
func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8If5() {
	if __ractx._ra5a46ecb8Cond6() {
		__ractx._ra5a46ecb8Then7()
	}
}
func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8IfInit10() {
	__ractx.v5 = __ractx.v0.verify(__ractx.v3)
}
func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8Then11() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v5
		panic(_ra5a46ecb8Return)
	}
}
func (__ractx *_ra5a46ecb8Ctx) _ra5a46ecb8If8() {
	__ractx._ra5a46ecb8IfInit10()
	if __ractx._ra5a46ecb8Cond9() {
		__ractx._ra5a46ecb8Then11()
	}
}
func (__ractx *_ra5a46ecb8Ctx) execute() {
	__ractx._ra5a46ecb8If1()
	__ractx._ra5a46ecb8Step4()
	__ractx._ra5a46ecb8If5()
	__ractx._ra5a46ecb8If8()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra5a46ecb8Return)
	}
}

var _ra5a46ecb8Return = &struct{}{}

type _ra5a46ecb8Loop struct {
	id        int
	breakLoop bool
}
