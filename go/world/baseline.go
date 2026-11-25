package world

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const (
	baselineName = "baseline.json"
	baselineTmp  = "baseline.json.tmp"
)

type baselineDisk struct {
	Time  int64             `json:"time"`
	Files map[string]string `json:"files"`
}

func (w *World) LoadBaseline() (result1 *Snapshot, result2 int64, result3 bool, result4 error) {
	__ractx := &_ra23b9b05dCtx{v0: w}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		result3 = __ractx.t3
		result4 = __ractx.t4
		_ra23b9b05dRecoverReturn(value)
	}()
	defer func() {
		_ra23b9b05dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra23b9b05dCtx struct {
	v0     *World
	t1     *Snapshot
	t2     int64
	t3     bool
	t4     error
	v5     []byte
	v6     error
	v7     baselineDisk
	v8     error
	defers []func()
}

func (__ractx *_ra23b9b05dCtx) _ra23b9b05dStep1() {
	__ractx.v5, __ractx.v6 = os.ReadFile(filepath.Join(__ractx.v0.State(), baselineName))
}
func (__ractx *_ra23b9b05dCtx) _ra23b9b05dCond3() bool {
	return os.IsNotExist(__ractx.v6)
}
func (__ractx *_ra23b9b05dCtx) _ra23b9b05dThen4() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3, __ractx.t4 = nil, 0, false, nil
		panic(_ra23b9b05dReturn)
	}
}
func (__ractx *_ra23b9b05dCtx) _ra23b9b05dIf2() {
	if __ractx._ra23b9b05dCond3() {
		__ractx._ra23b9b05dThen4()
	}
}
func (__ractx *_ra23b9b05dCtx) _ra23b9b05dCond6() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra23b9b05dCtx) _ra23b9b05dThen7() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3, __ractx.t4 = nil, 0, false, __ractx.v6
		panic(_ra23b9b05dReturn)
	}
}
func (__ractx *_ra23b9b05dCtx) _ra23b9b05dIf5() {
	if __ractx._ra23b9b05dCond6() {
		__ractx._ra23b9b05dThen7()
	}
}
func (__ractx *_ra23b9b05dCtx) _ra23b9b05dCond9() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra23b9b05dCtx) _ra23b9b05dIfInit10() {
	__ractx.v8 = json.Unmarshal(__ractx.v5, &__ractx.v7)
}
func (__ractx *_ra23b9b05dCtx) _ra23b9b05dThen11() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3, __ractx.t4 = nil, 0,
			false, fmt.Errorf("failed to parse baseline.json: %w", __ractx.v8)
		panic(_ra23b9b05dReturn)
	}
}
func (__ractx *_ra23b9b05dCtx) _ra23b9b05dIf8() {
	__ractx._ra23b9b05dIfInit10()
	if __ractx._ra23b9b05dCond9() {
		__ractx._ra23b9b05dThen11()
	}
}
