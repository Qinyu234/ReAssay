package shell

import (
	"context"
	"path/filepath"
	"testing"
)

type launched struct {
	name string
	args []string
}

func stubLaunch(t *testing.T) *launched {
	t.Helper()
	original := launch
	t.Cleanup(func() {
		launch = original
	})
	got := &launched{}
	launch = func(_ context.Context, name string, args []string) error {
		got.name = name
		got.args = append([]string(nil), args...)
		return nil
	}
	return got
}
func stubDiscovery(t *testing.T, browsers []candidate, opener func(string) (string, string, []string, bool)) {
	t.Helper()
	originalBrowsers, originalOpener := browserCandidates, fallbackOpener
	t.Cleanup(func() {
		browserCandidates = originalBrowsers
		fallbackOpener = originalOpener
	})
	browserCandidates = func() []candidate {
		return browsers
	}
	fallbackOpener = opener
}
func hasArg(args []string, want string) bool {
	for _, arg := range args {
		if arg == want {
			return true
		}
	}
	return false
}
func TestOpenPrefersEnvBrowser(t *testing.T) {
	__ractx := &_ra706450d0Ctx{v0: t}
	defer func() {
		value := recover()
		_ra706450d0RecoverReturn(value)
	}()
	defer func() {
		_ra706450d0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra706450d0Ctx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     *launched
	v4     string
	v5     string
	v6     error
	defers []func()
}

func (__ractx *_ra706450d0Ctx) _ra706450d0Step1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Step2() {
	__ractx.v0.Setenv("REASSAY_HOME", __ractx.v1)
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Step3() {
	__ractx.v2 = filepath.Join(__ractx.v0.TempDir(), "custom-edge.exe")
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Step4() {
	__ractx.v0.Setenv("REASSAY_BROWSER", __ractx.v2)
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Step5() {
	__ractx.v3 = stubLaunch(__ractx.v0)
	stubDiscovery(__ractx.v0, []candidate{{name: "ignored-edge", label: "Ignored Edge"}}, nil)
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Step6() {
	__ractx.v4 = "http://127.0.0.1:43210/"
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Step7() {
	__ractx.v5, __ractx.v6 = Open(context.Background(), __ractx.v4)
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Step11() {
	__ractx.v0.Fatalf("Open：%v", __ractx.v6)
}
func (__ractx *_ra706450d0Ctx) _ra706450d0Then10() {
	__ractx._ra706450d0Step11()
}
