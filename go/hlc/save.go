package hlc

import (
	"encoding/json"
	"errors"
	"fmt"
)

func (c *Clock) Save() (result1 error) {
	__ractx := &_rafd56ef60Ctx{v0: c}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rafd56ef60RecoverReturn(value)
	}()
	defer func() {
		_rafd56ef60RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rafd56ef60Ctx struct {
	v0     *Clock
	t1     error
	v2     []byte
	v3     error
	v4     error
	defers []func()
}

func (__ractx *_rafd56ef60Ctx) _rafd56ef60Step1() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60Cond3() bool {
	return __ractx.v0.path == ""
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60Then4() {
	{
		__ractx.t1 = errors.New("hlc: no persistence path configured")
		panic(_rafd56ef60Return)
	}
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60If2() {
	if __ractx._rafd56ef60Cond3() {
		__ractx._rafd56ef60Then4()
	}
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60Step5() {
	__ractx.v2, __ractx.v3 = json.Marshal(diskState{Wall: __ractx.v0.wall,
		Counter: __ractx.v0.counter, Node: __ractx.v0.node})
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60Cond7() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60Then8() {
	{
		__ractx.t1 = fmt.Errorf("hlc: encode state: %w", __ractx.v3)
		panic(_rafd56ef60Return)
	}
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60If6() {
	if __ractx._rafd56ef60Cond7() {
		__ractx._rafd56ef60Then8()
	}
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60Step9() {
	__ractx.v2 = append(__ractx.v2, '\n')
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60Cond11() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60IfInit12() {
	__ractx.v4 = writeFileAtomic(__ractx.v0.path, __ractx.v2)
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60Then13() {
	{
		__ractx.t1 = fmt.Errorf("hlc: save state %s: %w", __ractx.v0.path, __ractx.v4)
		panic(_rafd56ef60Return)
	}
}
func (__ractx *_rafd56ef60Ctx) _rafd56ef60If10() {
	__ractx._rafd56ef60IfInit12()
	if __ractx._rafd56ef60Cond11() {
		__ractx._rafd56ef60Then13()
	}
}
