package world

import "testing"

func verifyScaleSnapshot(t *testing.T, snapshot *Snapshot, count int, shared []byte, one *Snapshot) (result1 int64) {
	__ractx := &_rac7e916d6Ctx{v0: t, v1: snapshot, v2: count, v3: shared, v4: one}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		_rac7e916d6RecoverReturn(value)
	}()
	defer func() {
		_rac7e916d6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac7e916d6Ctx struct {
	v0     *testing.T
	v1     *Snapshot
	v2     int
	v3     []byte
	v4     *Snapshot
	t5     int64
	v6     int64
	v7     int
	v8     string
	v9     []byte
	v10    string
	v11    bool
	v12    string
	v13    string
	v14    bool
	defers []func()
}

func (__ractx *_rac7e916d6Ctx) _rac7e916d6Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Init3() {
	__ractx.v7 = 0
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Cond4() bool {
	return __ractx.v7 < __ractx.v2
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Step6() {
	__ractx.v8 = scalePath(__ractx.v7)
	__ractx.v9 = scaleContent(__ractx.v7)
	__ractx.v6 += int64(len(__ractx.v9))
	__ractx.v10, __ractx.v11 = __ractx.v1.Files[__ractx.v8]
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Cond8() bool {
	return !__ractx.v11
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Step10() {
	__ractx.v0.Fatalf("snapshot missed %s", __ractx.v8)
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Then9() {
	__ractx._rac7e916d6Step10()
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6If7() {
	if __ractx._rac7e916d6Cond8() {
		__ractx._rac7e916d6Then9()
	}
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Cond12() bool {
	return __ractx.v10 != __ractx.v12
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6IfInit13() {
	__ractx.v12 = digestOf(__ractx.v9)
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Step15() {
	__ractx.v0.Fatalf("digest of %s = %s, want %s", __ractx.v8, __ractx.v10, __ractx.v12)
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Then14() {
	__ractx._rac7e916d6Step15()
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6If11() {
	__ractx._rac7e916d6IfInit13()
	if __ractx._rac7e916d6Cond12() {
		__ractx._rac7e916d6Then14()
	}
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Loop5() {
	__ractx._rac7e916d6Step6()
	__ractx._rac7e916d6If7()
	__ractx._rac7e916d6If11()
}
func (__ractx *_rac7e916d6Ctx) _rac7e916d6Post16() {
	__ractx.v7++
}
