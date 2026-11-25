package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reassay/modelserver"
	"reassay/store"
)

func main() {
	__ractx := &_rab81187adCtx{}
	defer func() {
		value := recover()
		_rab81187adRecoverReturn(value)
	}()
	defer func() {
		_rab81187adRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab81187adCtx struct {
	v0     *string
	v1     *string
	v2     *string
	v3     *int
	v4     *string
	v5     string
	v6     error
	v7     net.IP
	v8     *modelserver.Server
	v9     net.Listener
	v10    *http.Server
	v11    chan os.Signal
	v12    context.Context
	v13    context.CancelFunc
	defers []func()
}

func (__ractx *_rab81187adCtx) _rab81187adStep1() {
	__ractx.v0 = flag.String("addr", "127.0.0.1:8790", "listen address (loopback only)")
	__ractx.v1 = flag.String("root", "", "state directory; defaults to ~/.reassay/modelserver (honors REASSAY_HOME)")
	__ractx.v2 = flag.String("db", "", "session SQLite database; defaults to sessions.db under the state directory")
}
func (__ractx *_rab81187adCtx) _rab81187adStep2() {
	__ractx.v3 = flag.Int("seats", 4, "max in-flight calls per provider")
}
func (__ractx *_rab81187adCtx) _rab81187adStep3() {
	__ractx.v4 = flag.String("configurations", filepath.Join(store.Home(),
		"configurations.json"),
		"configuration store file; defaults to configurations.json un"+"der $REASSAY_HOME or ~/.reassay")
	flag.Parse()
	__ractx.v5, _, __ractx.v6 = net.SplitHostPort(*__ractx.v0)
}
func (__ractx *_rab81187adCtx) _rab81187adCond5() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rab81187adCtx) _rab81187adStep7() {
	fail("cannot parse address: " + __ractx.v6.Error())
}
func (__ractx *_rab81187adCtx) _rab81187adThen6() {
	__ractx._rab81187adStep7()
}
func (__ractx *_rab81187adCtx) _rab81187adIf4() {
	if __ractx._rab81187adCond5() {
		__ractx._rab81187adThen6()
	}
}
func (__ractx *_rab81187adCtx) _rab81187adCond9() bool {
	return __ractx.v5 != "" && __ractx.v5 != "localhost"
}
func (__ractx *_rab81187adCtx) _rab81187adStep11() {
	__ractx.v7 = net.ParseIP(__ractx.v5)
}
func (__ractx *_rab81187adCtx) _rab81187adCond13() bool {
	return __ractx.v7 == nil || !__ractx.v7.IsLoopback()
}
func (__ractx *_rab81187adCtx) _rab81187adStep15() {
	fail(fmt.Sprintf("%s is not a loopback address: this service only listens on the local machine", __ractx.v5))
}
func (__ractx *_rab81187adCtx) _rab81187adThen14() {
	__ractx._rab81187adStep15()
}
func (__ractx *_rab81187adCtx) _rab81187adIf12() {
	if __ractx._rab81187adCond13() {
		__ractx._rab81187adThen14()
	}
}
func (__ractx *_rab81187adCtx) _rab81187adThen10() {
	__ractx._rab81187adStep11()
	__ractx._rab81187adIf12()
}
func (__ractx *_rab81187adCtx) _rab81187adIf8() {
	if __ractx._rab81187adCond9() {
		__ractx._rab81187adThen10()
	}
}
