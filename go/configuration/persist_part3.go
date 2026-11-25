package configuration

import (
	"fmt"
	"os"
)

func (__ractx *_ra441a84ecCtx) _ra441a84ecCond32() bool {
	return __ractx.v14 != nil
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIfInit33() {
	__ractx.v14 = __ractx.v10.Sync()
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecStep35() {
	__ractx.v10.Close()
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecThen34() {
	__ractx._ra441a84ecStep35()
	{
		__ractx.t1 = fmt.Errorf("configuration: sync temp file: %w", __ractx.v14)
		panic(_ra441a84ecReturn)
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIf31() {
	__ractx._ra441a84ecIfInit33()
	if __ractx._ra441a84ecCond32() {
		__ractx._ra441a84ecThen34()
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecCond37() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIfInit38() {
	__ractx.v15 = __ractx.v10.Close()
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecThen39() {
	{
		__ractx.t1 = fmt.Errorf("configuration: close temp file: %w", __ractx.v15)
		panic(_ra441a84ecReturn)
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIf36() {
	__ractx._ra441a84ecIfInit38()
	if __ractx._ra441a84ecCond37() {
		__ractx._ra441a84ecThen39()
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecCond41() bool {
	return __ractx.v16 != nil
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIfInit42() {
	__ractx.v16 = os.Rename(__ractx.v11, __ractx.v0.path)
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecThen43() {
	{
		__ractx.t1 = fmt.Errorf("configuration: replace store: %w", __ractx.v16)
		panic(_ra441a84ecReturn)
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecIf40() {
	__ractx._ra441a84ecIfInit42()
	if __ractx._ra441a84ecCond41() {
		__ractx._ra441a84ecThen43()
	}
}
func (__ractx *_ra441a84ecCtx) execute() {
	__ractx._ra441a84ecStep1()
	__ractx._ra441a84ecRange2()
	__ractx._ra441a84ecStep11()
	__ractx._ra441a84ecIf12()
	__ractx._ra441a84ecStep15()
	__ractx._ra441a84ecStep16()
	__ractx._ra441a84ecIf17()
	__ractx._ra441a84ecStep20()
	{
		deferFn := os.Remove
		var deferArg0 string = __ractx.v11
		__ractx.defers = append(__ractx.defers, func() {
			deferFn(deferArg0)
		})
	}
	__ractx._ra441a84ecIf21()
	__ractx._ra441a84ecIf26()
	__ractx._ra441a84ecIf31()
	__ractx._ra441a84ecIf36()
	__ractx._ra441a84ecIf40()
	{
		__ractx.t1 = nil
		panic(_ra441a84ecReturn)
	}
}

var _ra441a84ecReturn = &struct{}{}

type _ra441a84ecLoop struct {
	id        int
	breakLoop bool
}
