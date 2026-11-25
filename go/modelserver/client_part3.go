package modelserver

import (
	"encoding/json"
	"fmt"
	"io"
)

func (__ractx *_racd27a7bdCtx) _racd27a7bdIf32() {
	if __ractx._racd27a7bdCond33() {
		__ractx._racd27a7bdThen34()
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdCond36() bool {
	return __ractx.v11.StatusCode < 200 || __ractx.v11.StatusCode >= 300
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdStep38() {
	__ractx.v12, _ = io.ReadAll(io.LimitReader(__ractx.v11.Body, maxErrorBody))
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdThen37() {
	__ractx._racd27a7bdStep38()
	{
		__ractx.t3, __ractx.t4 = nil, fmt.Errorf("modelserver: /v1/chat returned %s: %s",
			__ractx.v11.Status, errorSnippet(__ractx.v12))
		panic(_racd27a7bdReturn)
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIf35() {
	if __ractx._racd27a7bdCond36() {
		__ractx._racd27a7bdThen37()
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdCond40() bool {
	return __ractx.v14 != nil
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIfInit41() {
	__ractx.v14 = json.NewDecoder(__ractx.v11.Body).Decode(&__ractx.v13)
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdThen42() {
	{
		__ractx.t3, __ractx.t4 = nil, fmt.Errorf("modelserver: receipt is not valid JSON: %w", __ractx.v14)
		panic(_racd27a7bdReturn)
	}
}
func (__ractx *_racd27a7bdCtx) _racd27a7bdIf39() {
	__ractx._racd27a7bdIfInit41()
	if __ractx._racd27a7bdCond40() {
		__ractx._racd27a7bdThen42()
	}
}
func (__ractx *_racd27a7bdCtx) execute() {
	__ractx._racd27a7bdIf1()
	__ractx._racd27a7bdIf4()
	__ractx._racd27a7bdStep7()
	__ractx._racd27a7bdIf8()
	__ractx._racd27a7bdStep11()
	__ractx._racd27a7bdStep12()
	__ractx._racd27a7bdIf13()
	__ractx._racd27a7bdStep16()
	__ractx._racd27a7bdIf17()
	__ractx._racd27a7bdIf21()
	__ractx._racd27a7bdStep26()
	__ractx._racd27a7bdIf27()
	__ractx._racd27a7bdStep31()
	__ractx._racd27a7bdIf32()
	{
		deferFn := __ractx.v11.Body.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._racd27a7bdIf35()
	{
		__ractx.v13 = *new(ChatResponse)
	}
	__ractx._racd27a7bdIf39()
	{
		__ractx.t3, __ractx.t4 = &__ractx.v13, nil
		panic(_racd27a7bdReturn)
	}
}

var _racd27a7bdReturn = &struct{}{}

type _racd27a7bdLoop struct {
	id        int
	breakLoop bool
}

func _racd27a7bdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racd27a7bdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racd27a7bdReturn {
		panic(value)
	}
}
