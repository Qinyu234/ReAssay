package telemetry

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func Open(stateDir string) (result1 *Recorder, result2 error) {
	__ractx := &_ra3ce4f3bCtx{v0: stateDir}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra3ce4f3bRecoverReturn(value)
	}()
	defer func() {
		_ra3ce4f3bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3ce4f3bCtx struct {
	v0     string
	t1     *Recorder
	t2     error
	v3     string
	v4     error
	v5     string
	v6     string
	v7     *os.File
	v8     error
	v9     otlpConfig
	v10    *Recorder
	v11    *spanExporter
	v12    []sdktrace.TracerProviderOption
	defers []func()
}

func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bCond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bThen3() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("telemetry: the state directory must not be empty")
		panic(_ra3ce4f3bReturn)
	}
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bIf1() {
	if __ractx._ra3ce4f3bCond2() {
		__ractx._ra3ce4f3bThen3()
	}
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bStep4() {
	__ractx.v3 = filepath.Join(__ractx.v0, tracesDirName)
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bCond6() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bIfInit7() {
	__ractx.v4 = os.MkdirAll(__ractx.v3, 0o755)
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bThen8() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("telemetry: create trace directory %s: %w", __ractx.v3, __ractx.v4)
		panic(_ra3ce4f3bReturn)
	}
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bIf5() {
	__ractx._ra3ce4f3bIfInit7()
	if __ractx._ra3ce4f3bCond6() {
		__ractx._ra3ce4f3bThen8()
	}
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bStep9() {
	__ractx.v5 = fmt.Sprintf("%d-%d.jsonl", os.Getpid(), time.Now().UnixNano())
	__ractx.v6 = filepath.Join(__ractx.v3, __ractx.v5)
	__ractx.v7, __ractx.v8 = os.OpenFile(__ractx.v6, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bCond11() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bThen12() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("telemetry: open trace file %s: %w", __ractx.v6, __ractx.v8)
		panic(_ra3ce4f3bReturn)
	}
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bIf10() {
	if __ractx._ra3ce4f3bCond11() {
		__ractx._ra3ce4f3bThen12()
	}
}
func (__ractx *_ra3ce4f3bCtx) _ra3ce4f3bStep13() {
	__ractx.v9 = resolveOTLPConfig(os.Getenv)
	__ractx.v10 = &Recorder{path: __ractx.v6, file: __ractx.v7,
		remoteEndpoint: __ractx.v9.endpoint, remoteDisabled: __ractx.v9.disabled}
}
