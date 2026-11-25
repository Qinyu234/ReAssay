package shell

import (
	"context"
	"path/filepath"
	"testing"
)

func _ra57cf70dbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra57cf70dbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestOpenUsesSeparateProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("REASSAY_HOME", home)
	t.Setenv("REASSAY_BROWSER", "")
	got := stubLaunch(t)
	stubDiscovery(t, []candidate{{name: "fake-edge", label: "Fake Edge"}}, nil)
	if _, err := Open(context.Background(), "http://127.0.0.1:2/"); err != nil {
		t.Fatalf("Open：%v", err)
	}
	want := "--user-data-dir=" + filepath.Join(home, "browser-profile")
	if !hasArg(got.args, want) {
		t.Fatalf("argv does not contain %q: %v", want, got.args)
	}
}
func TestOpenFallsBackToOpener(t *testing.T) {
	__ractx := &_ra85d6cb1bCtx{v0: t}
	defer func() {
		value := recover()
		_ra85d6cb1bRecoverReturn(value)
	}()
	defer func() {
		_ra85d6cb1bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra85d6cb1bCtx struct {
	v0     *testing.T
	v1     *launched
	v2     string
	v3     string
	v4     error
	defers []func()
}

func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bStep1() {
	__ractx.v0.Setenv("REASSAY_HOME", __ractx.v0.TempDir())
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bStep2() {
	__ractx.v0.Setenv("REASSAY_BROWSER", "")
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bStep3() {
	__ractx.v1 = stubLaunch(__ractx.v0)
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bStep4() {
	stubDiscovery(__ractx.v0, nil, func(url string) (string, string, []string, bool) {
		return "fake-open", "Fake Open", []string{url}, true
	})
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bStep5() {
	__ractx.v2 = "http://127.0.0.1:3/"
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bStep6() {
	__ractx.v3, __ractx.v4 = Open(context.Background(), __ractx.v2)
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bCond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bStep10() {
	__ractx.v0.Fatalf("Open：%v", __ractx.v4)
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bThen9() {
	__ractx._ra85d6cb1bStep10()
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bIf7() {
	if __ractx._ra85d6cb1bCond8() {
		__ractx._ra85d6cb1bThen9()
	}
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bCond12() bool {
	return __ractx.v1.name != "fake-open" || !hasArg(__ractx.v1.args, __ractx.v2)
}
