package store

import "testing"

func _ra641ac68All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra641ac68Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCreateWritesRootMeta(t *testing.T) {
	__ractx := &_rad4a4d484Ctx{v0: t}
	defer func() {
		value := recover()
		_rad4a4d484RecoverReturn(value)
	}()
	defer func() {
		_rad4a4d484RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad4a4d484Ctx struct {
	v0     *testing.T
	v1     *Store
	v2     *Session
	v3     error
	v4     string
	v5     string
	v6     int
	v7     string
	v8     *Session
	v9     []*Session
	v10    *Session
	defers []func()
}

func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.Create(`/work/root`, "deepseek", "flash")
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Cond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Then5() {
	__ractx._rad4a4d484Step6()
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484If3() {
	if __ractx._rad4a4d484Cond4() {
		__ractx._rad4a4d484Then5()
	}
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step7() {
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v2.Header, parent: "", root: __ractx.v2.ID(), depth: 0, kind: "root"})
	__ractx.v4, __ractx.v5, __ractx.v6, __ractx.v7 = metaRow(__ractx.v0, __ractx.v1, __ractx.v2.ID())
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Cond9() bool {
	return _raAny(func() bool {
		return __ractx.v4 != ""
	}, func() bool {
		return __ractx.v5 != __ractx.v2.ID()
	}, func() bool {
		return __ractx.v6 != 0
	}, func() bool {
		return __ractx.v7 != "root"
	})
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step11() {
	__ractx.v0.Fatalf("session_meta = %q %q %d %q", __ractx.v4, __ractx.v5, __ractx.v6, __ractx.v7)
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Then10() {
	__ractx._rad4a4d484Step11()
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484If8() {
	if __ractx._rad4a4d484Cond9() {
		__ractx._rad4a4d484Then10()
	}
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step12() {
	__ractx.v8, __ractx.v3 = __ractx.v1.Load(__ractx.v2.ID())
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Cond14() bool {
	return __ractx.v3 != nil
}
