package main

import (
	"context"
	"flag"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reassay/executor"
	"reassay/mcpserver"
	"reassay/store"
)

func main() {
	__ractx := &_raf13f48faCtx{}
	defer func() {
		value := recover()
		_raf13f48faRecoverReturn(value)
	}()
	defer func() {
		_raf13f48faRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf13f48faCtx struct {
	v0     *string
	v1     *string
	v2     *string
	v3     *string
	v4     *string
	v5     *string
	v6     *string
	v7     *string
	v8     *string
	v9     *string
	v10    *string
	v11    *bool
	v12    string
	v13    error
	v14    net.IP
	v15    string
	v16    *executor.Executor
	v17    *mcpserver.Server
	v18    net.Listener
	v19    *http.Server
	v20    chan os.Signal
	v21    context.Context
	v22    context.CancelFunc
	defers []func()
}

func (__ractx *_raf13f48faCtx) _raf13f48faStep1() {
	__ractx.v0 = flag.String("root", ".", "world root (this project)")
	__ractx.v1 = flag.String("addr", "127.0.0.1:8791", "listen address (loopback only)")
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep2() {
	__ractx.v2 = flag.String("db", "", "session database address; empty means the default SQLite")
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep3() {
	__ractx.v3 = flag.String("model", "",
		"modelserver address (e.g. http://127.0.0.1:8790); empty mean"+"s no model is connected and send returns 503")
	__ractx.v4 = flag.String("model-token-file", "",
		"modelserver token file; empty means read $REASSAY_MODEL_TOKE"+
			"N, and if that is unset read <HOME>/.reassay/modelserver/tok"+"en")
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep4() {
	__ractx.v5 = flag.String("owner", "", "registration name under the virtual root; defaults to the current OS user name")
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep5() {
	__ractx.v6 = flag.String("project", "", "project name of the mount point; defaults to the base name of the world root")
	__ractx.v7 = flag.String("provider", firstNonEmpty(os.Getenv("REASSAY_PROVIDER"),
		os.Getenv("LLM_PROVIDER")), "model provider name; used when the send request omits it")
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep6() {
	__ractx.v8 = flag.String("model-name",
		firstNonEmpty(os.Getenv("REASSAY_MODEL"), os.Getenv("LLM_MODEL")), "model name; used when the send request omits it")
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep7() {
	__ractx.v9 = flag.String("configurations", filepath.Join(store.Home(),
		"configurations.json"),
		"configuration store path; defaults to configurations.json un"+
			"der $REASSAY_HOME or ~/.reassay; pass an empty string to dis"+"able configuration binding")
	__ractx.v10 = flag.String("personas", "",
		"personas and skills directory path; empty means <root>/.reassay/personas.json")
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep8() {
	__ractx.v11 = flag.Bool("allow-irreversible", false,
		"allow irreversible operations without a checkpoint; defaults"+" to false, which refuses them")
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep9() {
	flag.Parse()
	__ractx.v12, _, __ractx.v13 = net.SplitHostPort(*__ractx.v1)
}
func (__ractx *_raf13f48faCtx) _raf13f48faCond11() bool {
	return __ractx.v13 != nil
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep13() {
	fail("cannot parse address: " + __ractx.v13.Error())
}
func (__ractx *_raf13f48faCtx) _raf13f48faThen12() {
	__ractx._raf13f48faStep13()
}
func (__ractx *_raf13f48faCtx) _raf13f48faIf10() {
	if __ractx._raf13f48faCond11() {
		__ractx._raf13f48faThen12()
	}
}
func (__ractx *_raf13f48faCtx) _raf13f48faCond15() bool {
	return __ractx.v12 != "" && __ractx.v12 != "localhost"
}
func (__ractx *_raf13f48faCtx) _raf13f48faStep17() {
	__ractx.v14 = net.ParseIP(__ractx.v12)
}
