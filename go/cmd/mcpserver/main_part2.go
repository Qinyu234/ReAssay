package main

import (
	"fmt"
	"reassay/executor"
	"reassay/mcpserver"
)

func (__ractx *_raf13f48faCtx) _raf13f48faCond19() bool {
	return __ractx.v14 == nil || !__ractx.v14.IsLoopback()
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep21() {
	fail(fmt.Sprintf("%s is not a loopback address: this service only listens on the local machine", __ractx.v12))
}
func (__ractx *_raf13f48faCtx) _raf13f48faThen20() {
	__ractx._raf13f48faStep21()
}
func (__ractx *_raf13f48faCtx) _raf13f48faIf18() {
	if __ractx._raf13f48faCond19() {
		__ractx._raf13f48faThen20()
	}
}
func (__ractx *_raf13f48faCtx) _raf13f48faThen16() {
	__ractx._raf13f48faStep17()
	__ractx._raf13f48faIf18()
}
func (__ractx *_raf13f48faCtx) _raf13f48faIf14() {
	if __ractx._raf13f48faCond15() {
		__ractx._raf13f48faThen16()
	}
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep22() {
	__ractx.v15 = ""
}
func (__ractx *_raf13f48faCtx) _raf13f48faCond24() bool {
	return *__ractx.v3 != ""
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep26() {
	__ractx.v15, __ractx.v13 = readModelToken(*__ractx.v4)
}
func (__ractx *_raf13f48faCtx) _raf13f48faCond28() bool {
	return __ractx.v13 != nil
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep30() {
	fail(__ractx.v13.Error())
}
func (__ractx *_raf13f48faCtx) _raf13f48faThen29() {
	__ractx._raf13f48faStep30()
}
func (__ractx *_raf13f48faCtx) _raf13f48faIf27() {
	if __ractx._raf13f48faCond28() {
		__ractx._raf13f48faThen29()
	}
}
func (__ractx *_raf13f48faCtx) _raf13f48faThen25() {
	__ractx._raf13f48faStep26()
	__ractx._raf13f48faIf27()
}
func (__ractx *_raf13f48faCtx) _raf13f48faIf23() {
	if __ractx._raf13f48faCond24() {
		__ractx._raf13f48faThen25()
	}
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep31() {
	__ractx.v16, __ractx.v13 = executor.Open(executor.Config{Root: *__ractx.v0,
		Owner: *__ractx.v5, Project: *__ractx.v6, AllowIrreversible: *__ractx.v11})
}
func (__ractx *_raf13f48faCtx) _raf13f48faCond33() bool {
	return __ractx.v13 != nil
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep35() {
	fail(__ractx.v13.Error())
}
func (__ractx *_raf13f48faCtx) _raf13f48faThen34() {
	__ractx._raf13f48faStep35()
}
func (__ractx *_raf13f48faCtx) _raf13f48faIf32() {
	if __ractx._raf13f48faCond33() {
		__ractx._raf13f48faThen34()
	}
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep36() {
	__ractx.v17, __ractx.v13 = mcpserver.New(mcpserver.Config{Root: *__ractx.v0,
		DB: *__ractx.v2, ModelURL: *__ractx.v3, ModelToken: __ractx.v15,
		Provider: *__ractx.v7, Model: *__ractx.v8, ConfigurationsPath: *__ractx.v9,
		PersonasPath: *__ractx.v10, Executor: __ractx.v16})
}
