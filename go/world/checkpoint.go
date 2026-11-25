package world

import (
	"errors"
	"fmt"
)

var ErrUnrecoverablePair = errors.New("record contains an unrecoverable inverse pair; refusing to write")

func Checkpoint(pairs []Pair) error {
	for index, pair := range pairs {
		if err := checkpointPair(pair); err != nil {
			return fmt.Errorf("%w: pair %d: %v", ErrUnrecoverablePair, index+1, err)
		}
	}
	return nil
}
func checkpointPair(pair Pair) (result1 error) {
	__ractx := &_raa04f51baCtx{v0: pair}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raa04f51baRecoverReturn(value)
	}()
	defer func() {
		_raa04f51baRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa04f51baCtx struct {
	v0     Pair
	t1     error
	v2     Op
	v3     Op
	defers []func()
	t5     Kind
}

func (__ractx *_raa04f51baCtx) _raa04f51baStep1() {
	__ractx.v2, __ractx.v3 = __ractx.v0.Forward, __ractx.v0.Inverse
}
func (__ractx *_raa04f51baCtx) _raa04f51baCond3() bool {
	return __ractx.v2.Kind == "" || __ractx.v3.Kind == ""
}
func (__ractx *_raa04f51baCtx) _raa04f51baThen4() {
	{
		__ractx.t1 = fmt.Errorf("forward=%s inverse=%s: kind must not be empty", __ractx.v2.Kind, __ractx.v3.Kind)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baIf2() {
	if __ractx._raa04f51baCond3() {
		__ractx._raa04f51baThen4()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase6() bool {
	return _raa04f51baAny(func() bool {
		return __ractx.t5 == KindExtEffect
	}, func() bool {
		return __ractx.t5 == KindExtEffectUndo
	})
}
func (__ractx *_raa04f51baCtx) _raa04f51baCaseBody7() {
	{
		__ractx.t1 = nil
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase8() bool {
	return __ractx.t5 == KindRedirect
}
func (__ractx *_raa04f51baCtx) _raa04f51baCaseBody9() {
	{
		__ractx.t1 = checkpointRestore(__ractx.v2.Path, __ractx.v0)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase10() bool {
	return __ractx.t5 == KindRedirectAppend
}
func (__ractx *_raa04f51baCtx) _raa04f51baCond13() bool {
	return __ractx.v3.Kind != KindRedirect
}
func (__ractx *_raa04f51baCtx) _raa04f51baThen14() {
	{
		__ractx.t1 = unrecoverablePair(__ractx.v0, __ractx.v2.Path)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baIf12() {
	if __ractx._raa04f51baCond13() {
		__ractx._raa04f51baThen14()
	}
}
