package world

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type Interrupt struct {
	At  time.Time `json:"at"`
	Cmd string    `json:"cmd"`
}

func (c *Chain) pendingPath() string {
	return filepath.Join(filepath.Dir(c.path), "pending.json")
}
func (c *Chain) Begin(cmd string) (result1 error) {
	__ractx := &_ra9c7bd216Ctx{v0: c, v1: cmd}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra9c7bd216RecoverReturn(value)
	}()
	defer func() {
		_ra9c7bd216RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9c7bd216Ctx struct {
	v0     *Chain
	v1     string
	t2     error
	v3     []byte
	v4     error
	v5     *os.File
	v6     error
	defers []func()
}

func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216Step1() {
	__ractx.v3, __ractx.v4 = json.Marshal(Interrupt{At: time.Now(), Cmd: __ractx.v1})
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216Then4() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra9c7bd216Return)
	}
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216If2() {
	if __ractx._ra9c7bd216Cond3() {
		__ractx._ra9c7bd216Then4()
	}
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216Step5() {
	__ractx.v5, __ractx.v4 = os.OpenFile(__ractx.v0.pendingPath(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216Cond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216Then8() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra9c7bd216Return)
	}
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216If6() {
	if __ractx._ra9c7bd216Cond7() {
		__ractx._ra9c7bd216Then8()
	}
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216Cond10() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216IfInit11() {
	_, __ractx.v6 = __ractx.v5.Write(append(__ractx.v3, '\n'))
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216Then12() {
	{
		__ractx.t2 = __ractx.v6
		panic(_ra9c7bd216Return)
	}
}
func (__ractx *_ra9c7bd216Ctx) _ra9c7bd216If9() {
	__ractx._ra9c7bd216IfInit11()
	if __ractx._ra9c7bd216Cond10() {
		__ractx._ra9c7bd216Then12()
	}
}
