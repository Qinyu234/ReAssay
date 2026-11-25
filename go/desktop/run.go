package desktop

import (
	"context"
	"io"
	"net"
	"net/http"
)

func Run(ctx context.Context, cfg Config) (result1 error) {
	__ractx := &_ra45451bc2Ctx{v0: ctx, v1: cfg}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra45451bc2RecoverReturn(value)
	}()
	defer func() {
		_ra45451bc2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra45451bc2Ctx struct {
	v0     context.Context
	v1     Config
	t2     error
	v3     error
	v4     net.Listener
	v5     error
	v6     string
	v7     io.Writer
	v8     io.Writer
	v9     http.Handler
	v10    *http.Server
	defers []func()
}

func (__ractx *_ra45451bc2Ctx) _ra45451bc2Cond2() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2IfInit3() {
	__ractx.v3 = validateStaticDir(__ractx.v1.StaticDir)
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Then4() {
	{
		__ractx.t2 = __ractx.v3
		panic(_ra45451bc2Return)
	}
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2If1() {
	__ractx._ra45451bc2IfInit3()
	if __ractx._ra45451bc2Cond2() {
		__ractx._ra45451bc2Then4()
	}
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Cond6() bool {
	return __ractx.v1.Addr == ""
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step8() {
	__ractx.v1.Addr = "127.0.0.1:0"
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Then7() {
	__ractx._ra45451bc2Step8()
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2If5() {
	if __ractx._ra45451bc2Cond6() {
		__ractx._ra45451bc2Then7()
	}
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step9() {
	__ractx.v4, __ractx.v5 = listenLoopback(__ractx.v1.Addr)
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Cond11() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Then12() {
	{
		__ractx.t2 = __ractx.v5
		panic(_ra45451bc2Return)
	}
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2If10() {
	if __ractx._ra45451bc2Cond11() {
		__ractx._ra45451bc2Then12()
	}
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Step13() {
	__ractx.v6, __ractx.v5 = AppURL(__ractx.v4.Addr().String())
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Cond15() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra45451bc2Ctx) _ra45451bc2Then16() {
	{
		__ractx.t2 = __ractx.v5
		panic(_ra45451bc2Return)
	}
}
