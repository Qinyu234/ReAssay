package kernel

import (
	"fmt"
	"reassay/world"
)

func (k *K) Apply(m Meta, ops []world.Op) (Receipt, error) {
	if m.Actor == "" {
		return Receipt{}, ErrNoActor
	}
	if len(ops) == 0 {
		return Receipt{}, nil
	}
	var out Receipt
	err := k.withLock(func() error {
		var err error
		out, err = k.applyLocked(m, ops)
		return err
	})
	return out, err
}
func (k *K) applyLocked(m Meta, ops []world.Op) (result1 Receipt, result2 error) {
	__ractx := &_ra4756916bCtx{v0: k, v1: m, v2: ops}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra4756916bRecoverReturn(value)
	}()
	defer func() {
		_ra4756916bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4756916bCtx struct {
	v0     *K
	v1     Meta
	v2     []world.Op
	t3     Receipt
	t4     error
	v5     string
	v6     string
	v7     error
	v8     []world.Pair
	v9     error
	defers []func()
}

func (__ractx *_ra4756916bCtx) _ra4756916bStep1() {
	__ractx.v5 = __ractx.v1.Group
}
func (__ractx *_ra4756916bCtx) _ra4756916bCond3() bool {
	return __ractx.v5 == ""
}
func (__ractx *_ra4756916bCtx) _ra4756916bStep5() {
	__ractx.v5 = world.NewGroup()
}
func (__ractx *_ra4756916bCtx) _ra4756916bThen4() {
	__ractx._ra4756916bStep5()
}
func (__ractx *_ra4756916bCtx) _ra4756916bIf2() {
	if __ractx._ra4756916bCond3() {
		__ractx._ra4756916bThen4()
	}
}
func (__ractx *_ra4756916bCtx) _ra4756916bStep6() {
	__ractx.v6 = __ractx.v1.Cmd
}
func (__ractx *_ra4756916bCtx) _ra4756916bCond8() bool {
	return __ractx.v6 == ""
}
func (__ractx *_ra4756916bCtx) _ra4756916bStep10() {
	__ractx.v6 = describe(__ractx.v2)
}
func (__ractx *_ra4756916bCtx) _ra4756916bThen9() {
	__ractx._ra4756916bStep10()
}
func (__ractx *_ra4756916bCtx) _ra4756916bIf7() {
	if __ractx._ra4756916bCond8() {
		__ractx._ra4756916bThen9()
	}
}
func (__ractx *_ra4756916bCtx) _ra4756916bCond12() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra4756916bCtx) _ra4756916bIfInit13() {
	__ractx.v7 = __ractx.v0.chain.Begin(__ractx.v6)
}
func (__ractx *_ra4756916bCtx) _ra4756916bThen14() {
	{
		__ractx.t3, __ractx.t4 = Receipt{},
			fmt.Errorf("cannot leave an interrupt marker; leaving the world untouched: %w", __ractx.v7)
		panic(_ra4756916bReturn)
	}
}
