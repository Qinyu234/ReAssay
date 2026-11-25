package world

import "crypto/sha256"

func checkpointRemove(pair Pair) (result1 error) {
	__ractx := &_ra3dacbe53Ctx{v0: pair}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra3dacbe53RecoverReturn(value)
	}()
	defer func() {
		_ra3dacbe53RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3dacbe53Ctx struct {
	v0     Pair
	t1     error
	v2     Op
	v3     Op
	defers []func()
	t5     Kind
}

func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53Step1() {
	__ractx.v2, __ractx.v3 = __ractx.v0.Forward, __ractx.v0.Inverse
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53Case3() bool {
	return __ractx.t5 == KindRm
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53Cond6() bool {
	return _raAny(func() bool {
		return __ractx.v3.Kind != KindRmUndo
	}, func() bool {
		return __ractx.v3.Path != __ractx.v2.Path
	}, func() bool {
		return len(__ractx.v3.Pre) != sha256.Size
	})
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53Then7() {
	{
		__ractx.t1 = unrecoverablePair(__ractx.v0, __ractx.v2.Path)
		panic(_ra3dacbe53Return)
	}
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53If5() {
	if __ractx._ra3dacbe53Cond6() {
		__ractx._ra3dacbe53Then7()
	}
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53CaseBody4() {
	__ractx._ra3dacbe53If5()
	{
		__ractx.t1 = nil
		panic(_ra3dacbe53Return)
	}
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53Case8() bool {
	return __ractx.t5 == KindRmUndo
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53Cond11() bool {
	return __ractx.v3.Kind != KindRm || __ractx.v3.Path != __ractx.v2.Path
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53Then12() {
	{
		__ractx.t1 = unrecoverablePair(__ractx.v0, __ractx.v2.Path)
		panic(_ra3dacbe53Return)
	}
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53If10() {
	if __ractx._ra3dacbe53Cond11() {
		__ractx._ra3dacbe53Then12()
	}
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53CaseBody9() {
	__ractx._ra3dacbe53If10()
	{
		__ractx.t1 = nil
		panic(_ra3dacbe53Return)
	}
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53SwitchDefault13() {
	{
		__ractx.t1 = unrecoverablePair(__ractx.v0, __ractx.v2.Path)
		panic(_ra3dacbe53Return)
	}
}
func (__ractx *_ra3dacbe53Ctx) _ra3dacbe53Case14() {
	if __ractx._ra3dacbe53Case8() {
		__ractx._ra3dacbe53CaseBody9()
		return
	} else {
		__ractx._ra3dacbe53SwitchDefault13()
	}
}
