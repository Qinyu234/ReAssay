package world

import "testing"

func TestSaveBaselineRoundTrip(t *testing.T) {
	__ractx := &_ra148241e9Ctx{v0: t}
	defer func() {
		value := recover()
		_ra148241e9RecoverReturn(value)
	}()
	defer func() {
		_ra148241e9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra148241e9Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     *Snapshot
	v5     error
	v6     int64
	v7     []byte
	v8     *Snapshot
	v9     int64
	v10    bool
	v11    string
	defers []func()
}

func (__ractx *_ra148241e9Ctx) _ra148241e9Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra148241e9Ctx) _ra148241e9IfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("README.md", []byte("hello\n"))
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then5() {
	__ractx._ra148241e9Step6()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If2() {
	__ractx._ra148241e9IfInit4()
	if __ractx._ra148241e9Cond3() {
		__ractx._ra148241e9Then5()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra148241e9Ctx) _ra148241e9IfInit9() {
	__ractx.v3 = __ractx.v1.WriteBytes("dir/a.txt", []byte("a"))
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then10() {
	__ractx._ra148241e9Step11()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If7() {
	__ractx._ra148241e9IfInit9()
	if __ractx._ra148241e9Cond8() {
		__ractx._ra148241e9Then10()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step12() {
	__ractx.v4, __ractx.v5 = __ractx.v1.Capture()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Cond14() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Then15() {
	__ractx._ra148241e9Step16()
}
func (__ractx *_ra148241e9Ctx) _ra148241e9If13() {
	if __ractx._ra148241e9Cond14() {
		__ractx._ra148241e9Then15()
	}
}
func (__ractx *_ra148241e9Ctx) _ra148241e9Step17() {
	__ractx.v6, __ractx.v5 = __ractx.v1.SaveBaseline(__ractx.v4)
}
