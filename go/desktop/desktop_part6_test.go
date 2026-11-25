package desktop

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func _ra344d0bd7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra344d0bd7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunBrowserFallback(t *testing.T) {
	root := t.TempDir()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var stderr bytes.Buffer
	err := Run(ctx, Config{StaticDir: root, Addr: "127.0.0.1:0",
		Stdout: &bytes.Buffer{}, Stderr: &stderr, FindBrowser: func() (string, error) {
			return "", errors.New("missing")
		}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stderr.String(), "Open the URL above") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
func TestRunLaunchesBrowser(t *testing.T) {
	__ractx := &_ra78aefcfaCtx{v0: t}
	defer func() {
		value := recover()
		_ra78aefcfaRecoverReturn(value)
	}()
	defer func() {
		_ra78aefcfaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra78aefcfaCtx struct {
	v0     *testing.T
	v1     string
	v2     context.Context
	v3     context.CancelFunc
	v4     string
	v5     []string
	v6     error
	defers []func()
}

func (__ractx *_ra78aefcfaCtx) _ra78aefcfaStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_ra78aefcfaCtx) _ra78aefcfaStep2() {
	__ractx.v2, __ractx.v3 = context.WithCancel(context.Background())
}
func (__ractx *_ra78aefcfaCtx) _ra78aefcfaStep3() {
	__ractx.v6 = Run(__ractx.v2, Config{StaticDir: __ractx.v1,
		Addr: "127.0.0.1:0", Stdout: &bytes.Buffer{}, Stderr: &bytes.Buffer{}, FindBrowser: func() (string, error) {
			return "msedge", nil
		}, LaunchBrowser: func(path string, args []string) error {
			__ractx.v4 = path
			__ractx.v5 = append([]string(nil), args...)
			__ractx.v3()
			return nil
		}})
}
func (__ractx *_ra78aefcfaCtx) _ra78aefcfaCond5() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra78aefcfaCtx) _ra78aefcfaStep7() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra78aefcfaCtx) _ra78aefcfaThen6() {
	__ractx._ra78aefcfaStep7()
}
func (__ractx *_ra78aefcfaCtx) _ra78aefcfaIf4() {
	if __ractx._ra78aefcfaCond5() {
		__ractx._ra78aefcfaThen6()
	}
}
