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
	"reassay/modelserver"
	"syscall"
	"time"
)

func (__ractx *_rab81187adCtx) _rab81187adStep16() {
	__ractx.v8, __ractx.v6 = modelserver.New(modelserver.Config{Root: *__ractx.v1,
		SessionDB: *__ractx.v2, Seats: *__ractx.v3, ConfigurationsPath: *__ractx.v4})
}
func (__ractx *_rab81187adCtx) _rab81187adCond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rab81187adCtx) _rab81187adStep20() {
	fail(__ractx.v6.Error())
}
func (__ractx *_rab81187adCtx) _rab81187adThen19() {
	__ractx._rab81187adStep20()
}
func (__ractx *_rab81187adCtx) _rab81187adIf17() {
	if __ractx._rab81187adCond18() {
		__ractx._rab81187adThen19()
	}
}
func (__ractx *_rab81187adCtx) _rab81187adStep21() {
	__ractx.v9, __ractx.v6 = net.Listen("tcp", *__ractx.v0)
}
func (__ractx *_rab81187adCtx) _rab81187adCond23() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rab81187adCtx) _rab81187adStep25() {
	fail("listen failed: " + __ractx.v6.Error())
}
func (__ractx *_rab81187adCtx) _rab81187adThen24() {
	__ractx._rab81187adStep25()
}
func (__ractx *_rab81187adCtx) _rab81187adIf22() {
	if __ractx._rab81187adCond23() {
		__ractx._rab81187adThen24()
	}
}
func (__ractx *_rab81187adCtx) _rab81187adStep26() {
	__ractx.v10 = &http.Server{Handler: __ractx.v8.Handler(), ReadHeaderTimeout: 10 * time.Second}
}
func (__ractx *_rab81187adCtx) _rab81187adStep27() {
	go func() {
		if err := __ractx.v10.Serve(__ractx.v9); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fail("server stopped: " + err.Error())
		}
	}()
}
func (__ractx *_rab81187adCtx) _rab81187adStep28() {
	fmt.Printf("modelserver listening on http://%s\n", __ractx.v9.Addr())
	fmt.Printf("token file %s\n", filepath.Join(__ractx.v8.Root(), "token"))
	fmt.Printf("seats %d / provider; state directory %s\n", *__ractx.v3, __ractx.v8.Root())
	__ractx.v11 = make(chan os.Signal, 1)
	signal.Notify(__ractx.v11, os.Interrupt, syscall.SIGTERM)
	<-__ractx.v11
	__ractx.v12, __ractx.v13 = context.WithTimeout(context.Background(), 5*time.Second)
}
func (__ractx *_rab81187adCtx) _rab81187adStep29() {
	_ = __ractx.v10.Shutdown(__ractx.v12)
}
func (__ractx *_rab81187adCtx) execute() {
	__ractx._rab81187adStep1()
	__ractx._rab81187adStep2()
	__ractx._rab81187adStep3()
	__ractx._rab81187adIf4()
	__ractx._rab81187adIf8()
	__ractx._rab81187adStep16()
	__ractx._rab81187adIf17()
	{
		deferFn := __ractx.v8.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rab81187adStep21()
	__ractx._rab81187adIf22()
	__ractx._rab81187adStep26()
	__ractx._rab81187adStep27()
	__ractx._rab81187adStep28()
	{
		deferFn := __ractx.v13
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rab81187adStep29()
}

var _rab81187adReturn = &struct{}{}
