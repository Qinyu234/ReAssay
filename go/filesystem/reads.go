package filesystem

import (
	"reassay/bash"
	"reassay/world"
)

func (m *Manager) readRecords(atom bash.Atom, cwd, call string) (result1 []Read) {
	__ractx := &_rabfbdfbe3Ctx{v0: m, v1: atom, v2: cwd, v3: call}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_rabfbdfbe3RecoverReturn(value)
	}()
	defer func() {
		_rabfbdfbe3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabfbdfbe3Ctx struct {
	v0     *Manager
	v1     bash.Atom
	v2     string
	v3     string
	t4     []Read
	v5     []string
	v6     []Read
	v7     string
	v8     bool
	v9     error
	v10    []byte
	v11    error
	defers []func()
	t13    []string
}

func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3Step1() {
	__ractx.v5 = bash.ReadPaths(__ractx.v0.world, __ractx.v1, __ractx.v2)
	__ractx.v6 = make([]Read, 0, len(__ractx.v5))
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3RangeValue3() {
	__ractx.t13 = __ractx.v5
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3Cond6() bool {
	return __ractx.v9 == nil && __ractx.v8
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3IfInit7() {
	__ractx.v8, __ractx.v9 = __ractx.v0.world.IsDir(__ractx.v7)
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3Step9() {
	__ractx.v6 = append(__ractx.v6, Read{Path: __ractx.v7, Via: readVia(__ractx.v1), Call: __ractx.v3, Dir: true})
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3Then8() {
	__ractx._rabfbdfbe3Step9()
	panic(_rabfbdfbe3Loop{id: 1, breakLoop: false})
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3If5() {
	__ractx._rabfbdfbe3IfInit7()
	if __ractx._rabfbdfbe3Cond6() {
		__ractx._rabfbdfbe3Then8()
	}
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3Step10() {
	__ractx.v10, __ractx.v11 = __ractx.v0.world.ReadBytes(__ractx.v7)
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3Cond12() bool {
	return __ractx.v11 != nil
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3Then13() {
	panic(_rabfbdfbe3Loop{id: 1, breakLoop: false})
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3If11() {
	if __ractx._rabfbdfbe3Cond12() {
		__ractx._rabfbdfbe3Then13()
	}
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3Step14() {
	__ractx.v6 = append(__ractx.v6, Read{Path: __ractx.v7,
		Digest: world.DigestOf(__ractx.v10), Bytes: len(__ractx.v10), Via: readVia(__ractx.v1), Call: __ractx.v3})
}
func (__ractx *_rabfbdfbe3Ctx) _rabfbdfbe3Loop4() {
	__ractx._rabfbdfbe3If5()
	__ractx._rabfbdfbe3Step10()
	__ractx._rabfbdfbe3If11()
	__ractx._rabfbdfbe3Step14()
}
