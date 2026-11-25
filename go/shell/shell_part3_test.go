package shell

import (
	"context"
	"testing"
)

func _ra706450d0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra706450d0Loop)
	if !_ra706450d0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra706450d0LoopMatches(signal _ra706450d0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra706450d0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra706450d0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestOpenFallsBackWhenNoBrowser(t *testing.T) {
	__ractx := &_ra57cf70dbCtx{v0: t}
	defer func() {
		value := recover()
		_ra57cf70dbRecoverReturn(value)
	}()
	defer func() {
		_ra57cf70dbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra57cf70dbCtx struct {
	v0     *testing.T
	v1     *launched
	v2     string
	v3     error
	defers []func()
}

func (__ractx *_ra57cf70dbCtx) _ra57cf70dbStep1() {
	__ractx.v0.Setenv("REASSAY_HOME", __ractx.v0.TempDir())
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbStep2() {
	__ractx.v0.Setenv("REASSAY_BROWSER", "")
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbStep3() {
	__ractx.v1 = stubLaunch(__ractx.v0)
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbStep4() {
	stubDiscovery(__ractx.v0, nil, func(string) (string, string, []string, bool) {
		return "", "", nil, false
	})
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbStep5() {
	__ractx.v2, __ractx.v3 = Open(context.Background(), "http://127.0.0.1:1/")
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbCond7() bool {
	return __ractx.v3 == nil
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbStep9() {
	__ractx.v0.Fatal("without a browser it must error so the caller can print the URL")
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbThen8() {
	__ractx._ra57cf70dbStep9()
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbIf6() {
	if __ractx._ra57cf70dbCond7() {
		__ractx._ra57cf70dbThen8()
	}
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbCond11() bool {
	return __ractx.v2 == ""
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbStep13() {
	__ractx.v0.Fatal("how must still be printable on failure")
}
func (__ractx *_ra57cf70dbCtx) _ra57cf70dbThen12() {
	__ractx._ra57cf70dbStep13()
}
