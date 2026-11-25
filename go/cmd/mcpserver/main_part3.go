package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"reassay/world"
	"syscall"
	"time"
)

func (__ractx *_raf13f48faCtx) _raf13f48faCond38() bool {
	return __ractx.v13 != nil
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep40() {
	fail(__ractx.v13.Error())
}
func (__ractx *_raf13f48faCtx) _raf13f48faThen39() {
	__ractx._raf13f48faStep40()
}
func (__ractx *_raf13f48faCtx) _raf13f48faIf37() {
	if __ractx._raf13f48faCond38() {
		__ractx._raf13f48faThen39()
	}
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep41() {
	__ractx.v18, __ractx.v13 = net.Listen("tcp", *__ractx.v1)
}
func (__ractx *_raf13f48faCtx) _raf13f48faCond43() bool {
	return __ractx.v13 != nil
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep45() {
	fail("listen failed: " + __ractx.v13.Error())
}
func (__ractx *_raf13f48faCtx) _raf13f48faThen44() {
	__ractx._raf13f48faStep45()
}
func (__ractx *_raf13f48faCtx) _raf13f48faIf42() {
	if __ractx._raf13f48faCond43() {
		__ractx._raf13f48faThen44()
	}
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep46() {
	__ractx.v19 = &http.Server{Handler: __ractx.v17.Handler(), ReadHeaderTimeout: 10 * time.Second}
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep47() {
	go func() {
		if err := __ractx.v19.Serve(__ractx.v18); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fail("server stopped: " + err.Error())
		}
	}()
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep48() {
	fmt.Printf("mcpserver listening on http://%s\n", __ractx.v18.Addr())
	fmt.Printf("token file %s\n", filepath.Join(*__ractx.v0, world.StateDir, "token"))
	fmt.Printf("world %s\n", *__ractx.v0)
}
func (__ractx *_raf13f48faCtx) _raf13f48faCond50() bool {
	return *__ractx.v3 == ""
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep52() {
	fmt.Println("modelserver is not configured: send returns 503")
}
func (__ractx *_raf13f48faCtx) _raf13f48faThen51() {
	__ractx._raf13f48faStep52()
}
func (__ractx *_raf13f48faCtx) _raf13f48faIf49() {
	if __ractx._raf13f48faCond50() {
		__ractx._raf13f48faThen51()
		return
	} else {
		__ractx._raf13f48faElse53()
	}
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep54() {
	fmt.Printf("modelserver %s\n", *__ractx.v3)
}
func (__ractx *_raf13f48faCtx) _raf13f48faElse53() {
	__ractx._raf13f48faStep54()
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep55() {
	__ractx.v20 = make(chan os.Signal, 1)
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep56() {
	signal.Notify(__ractx.v20, os.Interrupt, syscall.SIGTERM)
	<-__ractx.v20
	__ractx.v21, __ractx.v22 = context.WithTimeout(context.Background(), 5*time.Second)
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep57() {
	_ = __ractx.v19.Shutdown(__ractx.v21)
}
