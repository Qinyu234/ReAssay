package world

import "testing"

func TestSpliceRestoreIsContentAnchored(t *testing.T) {
	__ractx := &_racfad897Ctx{v0: t}
	defer func() {
		value := recover()
		_racfad897RecoverReturn(value)
	}()
	defer func() {
		_racfad897RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _racfad897Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     Op
	v4     Op
	v5     error
	v6     error
	v7     error
	v8     error
	v9     []byte
	defers []func()
}

func (__ractx *_racfad897Ctx) _racfad897Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_racfad897Ctx) _racfad897Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_racfad897Ctx) _racfad897IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("p", []byte("abc"))
}
func (__ractx *_racfad897Ctx) _racfad897Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_racfad897Ctx) _racfad897Then5() {
	__ractx._racfad897Step6()
}
func (__ractx *_racfad897Ctx) _racfad897If2() {
	__ractx._racfad897IfInit4()
	if __ractx._racfad897Cond3() {
		__ractx._racfad897Then5()
	}
}
func (__ractx *_racfad897Ctx) _racfad897Step7() {
	__ractx.v3 = Op{Kind: KindSplice, Path: "p", Off: 1, Drop: 1, Content: []byte("XY")}
	__ractx.v4, __ractx.v5 = __ractx.v3.Inverse(__ractx.v1)
}
func (__ractx *_racfad897Ctx) _racfad897Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_racfad897Ctx) _racfad897Step11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_racfad897Ctx) _racfad897Then10() {
	__ractx._racfad897Step11()
}
func (__ractx *_racfad897Ctx) _racfad897If8() {
	if __ractx._racfad897Cond9() {
		__ractx._racfad897Then10()
	}
}
func (__ractx *_racfad897Ctx) _racfad897Cond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_racfad897Ctx) _racfad897IfInit14() {
	__ractx.v6 = __ractx.v3.Apply(__ractx.v1)
}
func (__ractx *_racfad897Ctx) _racfad897Step16() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_racfad897Ctx) _racfad897Then15() {
	__ractx._racfad897Step16()
}
func (__ractx *_racfad897Ctx) _racfad897If12() {
	__ractx._racfad897IfInit14()
	if __ractx._racfad897Cond13() {
		__ractx._racfad897Then15()
	}
}
func (__ractx *_racfad897Ctx) _racfad897Cond18() bool {
	return __ractx.v7 != nil
}
