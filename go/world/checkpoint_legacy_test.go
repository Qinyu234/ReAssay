package world

import (
	"encoding/json"
	"testing"
)

func TestLegacyRecordWithoutTraceStillVerifies(t *testing.T) {
	__ractx := &_rab1b5af93Ctx{v0: t}
	defer func() {
		value := recover()
		_rab1b5af93RecoverReturn(value)
	}()
	defer func() {
		_rab1b5af93RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab1b5af93Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     Record
	v5     string
	v6     []byte
	v7     error
	v8     error
	defers []func()
}

func (__ractx *_rab1b5af93Ctx) _rab1b5af93Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Then4() {
	__ractx._rab1b5af93Step5()
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93If2() {
	if __ractx._rab1b5af93Cond3() {
		__ractx._rab1b5af93Then4()
	}
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Step6() {
	__ractx.v4 = Record{Seq: 1, Cmd: "write a.txt",
		Pairs: []Pair{{Forward: Op{Kind: KindRedirect, Path: "a.txt", Content: []byte("a")}}}}
	__ractx.v5, __ractx.v3 = __ractx.v4.digest()
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Then9() {
	__ractx._rab1b5af93Step10()
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93If7() {
	if __ractx._rab1b5af93Cond8() {
		__ractx._rab1b5af93Then9()
	}
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Step11() {
	__ractx.v4.Hash = __ractx.v5
	__ractx.v6, __ractx.v3 = json.Marshal(__ractx.v4)
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Cond13() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Step15() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Then14() {
	__ractx._rab1b5af93Step15()
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93If12() {
	if __ractx._rab1b5af93Cond13() {
		__ractx._rab1b5af93Then14()
	}
}
func (__ractx *_rab1b5af93Ctx) _rab1b5af93Step16() {
	writeChainRaw(__ractx.v0, __ractx.v2, []string{string(__ractx.v6)})
}
