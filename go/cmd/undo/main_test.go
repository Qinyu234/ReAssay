package main

import (
	"reassay/world"
	"testing"
)

type appendWriteArgs struct {
	t       *testing.T
	w       *world.World
	chain   *world.Chain
	path    string
	content string
	group   string
}

func appendWrite(args appendWriteArgs) {
	__ractx := &_ra482a28d1Ctx{v0: args.t, v1: args.w, v2: args.chain, v3: args.path, v4: args.content, v5: args.group}
	defer func() {
		value := recover()
		_ra482a28d1RecoverReturn(value)
	}()
	defer func() {
		_ra482a28d1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra482a28d1Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     *world.Chain
	v3     string
	v4     string
	v5     string
	v6     world.Op
	v7     world.Op
	v8     error
	v9     error
	v10    error
	defers []func()
}

func (__ractx *_ra482a28d1Ctx) _ra482a28d1Step1() {
	__ractx.v0.Helper()
	__ractx.v6 = world.Op{Kind: world.KindRedirect, Path: __ractx.v3, Content: []byte(__ractx.v4)}
	__ractx.v7, __ractx.v8 = __ractx.v6.Inverse(__ractx.v1)
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1Cond3() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1Step5() {
	__ractx.v0.Fatalf("inverse %s: %v", __ractx.v3, __ractx.v8)
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1Then4() {
	__ractx._ra482a28d1Step5()
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1If2() {
	if __ractx._ra482a28d1Cond3() {
		__ractx._ra482a28d1Then4()
	}
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1Cond7() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1IfInit8() {
	__ractx.v9 = __ractx.v6.Apply(__ractx.v1)
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1Step10() {
	__ractx.v0.Fatalf("apply %s: %v", __ractx.v3, __ractx.v9)
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1Then9() {
	__ractx._ra482a28d1Step10()
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1If6() {
	__ractx._ra482a28d1IfInit8()
	if __ractx._ra482a28d1Cond7() {
		__ractx._ra482a28d1Then9()
	}
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1Cond12() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1IfInit13() {
	_, __ractx.v10 = __ractx.v2.AppendAtom("write "+__ractx.v3,
		"", __ractx.v5, 1, []world.Pair{{Forward: __ractx.v6, Inverse: __ractx.v7}})
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1Step15() {
	__ractx.v0.Fatalf("append %s: %v", __ractx.v3, __ractx.v10)
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1Then14() {
	__ractx._ra482a28d1Step15()
}
func (__ractx *_ra482a28d1Ctx) _ra482a28d1If11() {
	__ractx._ra482a28d1IfInit13()
	if __ractx._ra482a28d1Cond12() {
		__ractx._ra482a28d1Then14()
	}
}
func (__ractx *_ra482a28d1Ctx) execute() {
	__ractx._ra482a28d1Step1()
	__ractx._ra482a28d1If2()
	__ractx._ra482a28d1If6()
	__ractx._ra482a28d1If11()
}
