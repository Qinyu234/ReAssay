package llm

import (
	"bufio"
	"io"
	"strings"
)

type sseEvent struct {
	Event string
	Data  string
}

func readSSE(r io.Reader, fn func(sseEvent) error) (result1 error) {
	__ractx := &_ra2fd3e2dcCtx{v0: r, v1: fn}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra2fd3e2dcRecoverReturn(value)
	}()
	defer func() {
		_ra2fd3e2dcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2fd3e2dcCtx struct {
	v0     io.Reader
	v1     func(sseEvent) error
	t2     error
	v3     *bufio.Scanner
	v4     string
	v5     []string
	v6     func() error
	v7     string
	v8     error
	v9     string
	v10    string
	v11    error
	defers []func()
	t13    string
}

func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcStep1() {
	__ractx.v3 = bufio.NewScanner(__ractx.v0)
	__ractx.v3.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)
	__ractx.v3.Split(scanSSELines)
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcStep2() {
	__ractx.v6 = func() error {
		if __ractx.v4 == "" && len(__ractx.v5) == 0 {
			return nil
		}
		ev := sseEvent{Event: __ractx.v4, Data: strings.Join(__ractx.v5, "\n")}
		__ractx.v4, __ractx.v5 = "", nil
		return __ractx.v1(ev)
	}
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCond4() bool {
	return __ractx.v3.Scan()
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcStep6() {
	__ractx.v7 = __ractx.v3.Text()
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCond8() bool {
	return __ractx.v7 == ""
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCond11() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcIfInit12() {
	__ractx.v8 = __ractx.v6()
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcThen13() {
	{
		__ractx.t2 = __ractx.v8
		panic(_ra2fd3e2dcReturn)
	}
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcIf10() {
	__ractx._ra2fd3e2dcIfInit12()
	if __ractx._ra2fd3e2dcCond11() {
		__ractx._ra2fd3e2dcThen13()
	}
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcThen9() {
	__ractx._ra2fd3e2dcIf10()
	panic(_ra2fd3e2dcLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcIf7() {
	if __ractx._ra2fd3e2dcCond8() {
		__ractx._ra2fd3e2dcThen9()
	}
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCond15() bool {
	return strings.HasPrefix(__ractx.v7, ":")
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcThen16() {
	panic(_ra2fd3e2dcLoop{id: 1, breakLoop: false})
}
