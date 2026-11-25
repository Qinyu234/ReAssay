package store

import (
	"strings"
	"testing"
)

func _ra6e8e29bbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSessionCreateValidatesProviderAndModel(t *testing.T) {
	__ractx := &_ra44d006a9Ctx{v0: t}
	defer func() {
		value := recover()
		_ra44d006a9RecoverReturn(value)
	}()
	defer func() {
		_ra44d006a9RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra44d006a9Ctx struct {
	v0 *testing.T
	v1 *Store
	v2 []struct {
		name     string
		provider string
		model    string
	}
	v3 struct {
		name     string
		provider string
		model    string
	}
	v4     []*Session
	v5     error
	defers []func()
	t7     []struct {
		name     string
		provider string
		model    string
	}
}

func (__ractx *_ra44d006a9Ctx) _ra44d006a9Step1() {
	__ractx.v1 = openTest(__ractx.v0)
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Step2() {
	__ractx.v2 = []struct {
		name     string
		provider string
		model    string
	}{{"empty provider", "", "flash"}, {"blank provider", "  ",
		"flash"}, {"empty model", "deepseek", ""}, {"blank model", "deepseek", "\t"}}
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9RangeValue4() {
	__ractx.t7 = __ractx.v2
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Step6() {
	__ractx.v0.Run(__ractx.v3.name, func(t *testing.T) {
		_, err := __ractx.v1.Create(`/work/a`, __ractx.v3.provider, __ractx.v3.model)
		if err == nil || !strings.Contains(err.Error(), "must not be empty") {
			t.Fatalf("error = %v，want non-empty validation error", err)
		}
	})
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Loop5() {
	__ractx._ra44d006a9Step6()
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Range3() {
	__ractx._ra44d006a9RangeValue4()
	for _, __ractx.v3 = range __ractx.t7 {
		if _ra44d006a9RunLoop(1, func() {
			__ractx._ra44d006a9Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Step7() {
	__ractx.v4, __ractx.v5 = __ractx.v1.List()
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Cond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Step11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra44d006a9Ctx) _ra44d006a9Then10() {
	__ractx._ra44d006a9Step11()
}
