package world

import (
	"context"
	"sync"
)

type Snapshot struct {
	Files map[string]string `json:"files"`
}

const maxCaptureWorkers = 16

func (w *World) Capture() (result1 *Snapshot, result2 error) {
	__ractx := &_ra65da0dfaCtx{v0: w}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra65da0dfaRecoverReturn(value)
	}()
	defer func() {
		_ra65da0dfaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra65da0dfaCtx struct {
	v0     *World
	t1     *Snapshot
	t2     error
	v3     []string
	v4     error
	v5     *Snapshot
	v6     int
	v7     context.Context
	v8     context.CancelFunc
	v9     chan string
	v10    chan captureResult
	v11    sync.WaitGroup
	v12    int
	v13    error
	v14    captureResult
	defers []func()
	t16    chan captureResult
}

func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep1() {
	__ractx.v3, __ractx.v4 = __ractx.v0.List()
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaThen4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_ra65da0dfaReturn)
	}
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaIf2() {
	if __ractx._ra65da0dfaCond3() {
		__ractx._ra65da0dfaThen4()
	}
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep5() {
	__ractx.v5 = &Snapshot{Files: make(map[string]string, len(__ractx.v3))}
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaCond7() bool {
	return len(__ractx.v3) == 0
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaThen8() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v5, nil
		panic(_ra65da0dfaReturn)
	}
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaIf6() {
	if __ractx._ra65da0dfaCond7() {
		__ractx._ra65da0dfaThen8()
	}
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep9() {
	__ractx.v6 = captureWorkers(len(__ractx.v3))
	__ractx.v7, __ractx.v8 = context.WithCancel(context.Background())
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep10() {
	__ractx.v9 = make(chan string)
	__ractx.v10 = make(chan captureResult, __ractx.v6)
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaInit12() {
	__ractx.v12 = 0
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaCond13() bool {
	return __ractx.v12 < __ractx.v6
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep15() {
	__ractx.v11.Add(1)
}
func (__ractx *_ra65da0dfaCtx) _ra65da0dfaStep16() {
	go captureWorker(__ractx.v7, __ractx.v0, __ractx.v9, __ractx.v10, &__ractx.v11)
}
