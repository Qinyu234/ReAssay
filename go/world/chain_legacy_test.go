package world

import (
	"encoding/json"
	"os"
	"testing"
	"time"
)

func TestLegacyChainWithoutHashesIsRejected(t *testing.T) {
	__ractx := &_radf101357Ctx{v0: t}
	defer func() {
		value := recover()
		_radf101357RecoverReturn(value)
	}()
	defer func() {
		_radf101357RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _radf101357Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     []byte
	v5     error
	v6     []byte
	v7     error
	v8     error
	v9     error
	v10    []byte
	defers []func()
}

func (__ractx *_radf101357Ctx) _radf101357Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_radf101357Ctx) _radf101357Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_radf101357Ctx) _radf101357Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_radf101357Ctx) _radf101357Then4() {
	__ractx._radf101357Step5()
}
func (__ractx *_radf101357Ctx) _radf101357If2() {
	if __ractx._radf101357Cond3() {
		__ractx._radf101357Then4()
	}
}
func (__ractx *_radf101357Ctx) _radf101357Step6() {
	__ractx.v4, __ractx.v3 = json.Marshal(Record{Seq: 1,
		At: time.Now(), Cmd: "write a.txt", Pairs: []Pair{{Forward: Op{Kind: KindRedirect,
			Path: "a.txt", Content: []byte("a")}}}})
}
func (__ractx *_radf101357Ctx) _radf101357Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_radf101357Ctx) _radf101357Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_radf101357Ctx) _radf101357Then9() {
	__ractx._radf101357Step10()
}
func (__ractx *_radf101357Ctx) _radf101357If7() {
	if __ractx._radf101357Cond8() {
		__ractx._radf101357Then9()
	}
}
func (__ractx *_radf101357Ctx) _radf101357Cond12() bool {
	return __ractx.v5 != nil
}
func (__ractx *_radf101357Ctx) _radf101357IfInit13() {
	__ractx.v5 = os.WriteFile(__ractx.v2.Path(), append(__ractx.v4, '\n'), 0o644)
}
func (__ractx *_radf101357Ctx) _radf101357Step15() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_radf101357Ctx) _radf101357Then14() {
	__ractx._radf101357Step15()
}
func (__ractx *_radf101357Ctx) _radf101357If11() {
	__ractx._radf101357IfInit13()
	if __ractx._radf101357Cond12() {
		__ractx._radf101357Then14()
	}
}
func (__ractx *_radf101357Ctx) _radf101357Step16() {
	__ractx.v6, __ractx.v3 = os.ReadFile(__ractx.v2.Path())
}
