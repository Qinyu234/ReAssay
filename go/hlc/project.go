package hlc

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func Open(stateDir string) (*Clock, error) {
	node, err := NodeID(stateDir)
	if err != nil {
		return nil, err
	}
	return New(node, filepath.Join(stateDir, "hlc.json"))
}
func NodeID(stateDir string) (result1 string, result2 error) {
	__ractx := &_raa21d479cCtx{v0: stateDir}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raa21d479cRecoverReturn(value)
	}()
	defer func() {
		_raa21d479cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa21d479cCtx struct {
	v0     string
	t1     string
	t2     error
	v3     string
	v4     []byte
	v5     error
	v6     string
	v7     error
	v8     string
	v9     error
	defers []func()
}

func (__ractx *_raa21d479cCtx) _raa21d479cStep1() {
	__ractx.v3 = filepath.Join(__ractx.v0, "node")
	__ractx.v4, __ractx.v5 = os.ReadFile(__ractx.v3)
}
func (__ractx *_raa21d479cCtx) _raa21d479cCond3() bool {
	return __ractx.v5 == nil
}
func (__ractx *_raa21d479cCtx) _raa21d479cCond6() bool {
	return __ractx.v6 != ""
}
func (__ractx *_raa21d479cCtx) _raa21d479cIfInit7() {
	__ractx.v6 = strings.TrimSpace(string(__ractx.v4))
}
func (__ractx *_raa21d479cCtx) _raa21d479cThen8() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v6, nil
		panic(_raa21d479cReturn)
	}
}
func (__ractx *_raa21d479cCtx) _raa21d479cIf5() {
	__ractx._raa21d479cIfInit7()
	if __ractx._raa21d479cCond6() {
		__ractx._raa21d479cThen8()
	}
}
func (__ractx *_raa21d479cCtx) _raa21d479cThen4() {
	__ractx._raa21d479cIf5()
}
func (__ractx *_raa21d479cCtx) _raa21d479cIf2() {
	if __ractx._raa21d479cCond3() {
		__ractx._raa21d479cThen4()
		return
	} else {
		__ractx._raa21d479cElse9()
	}
}
func (__ractx *_raa21d479cCtx) _raa21d479cCond11() bool {
	return !errors.Is(__ractx.v5, fs.ErrNotExist)
}
func (__ractx *_raa21d479cCtx) _raa21d479cThen12() {
	{
		__ractx.t1, __ractx.t2 = "", __ractx.v5
		panic(_raa21d479cReturn)
	}
}
func (__ractx *_raa21d479cCtx) _raa21d479cIf10() {
	if __ractx._raa21d479cCond11() {
		__ractx._raa21d479cThen12()
	}
}
func (__ractx *_raa21d479cCtx) _raa21d479cElse9() {
	__ractx._raa21d479cIf10()
}
func (__ractx *_raa21d479cCtx) _raa21d479cCond14() bool {
	return __ractx.v7 != nil
}
