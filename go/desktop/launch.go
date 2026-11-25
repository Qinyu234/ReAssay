package desktop

import (
	"fmt"
	"io"
	"os/exec"
)

func LaunchBrowser(path string, args []string) error {
	cmd := exec.Command(path, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
func openBrowser(cfg Config, appURL string, stderr io.Writer) {
	__ractx := &_raf11df14eCtx{v0: cfg, v1: appURL, v2: stderr}
	defer func() {
		value := recover()
		_raf11df14eRecoverReturn(value)
	}()
	defer func() {
		_raf11df14eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf11df14eCtx struct {
	v0     Config
	v1     string
	v2     io.Writer
	v3     func() (string, error)
	v4     func(string, []string) error
	v5     string
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_raf11df14eCtx) _raf11df14eStep1() {
	__ractx.v3 = __ractx.v0.FindBrowser
}
func (__ractx *_raf11df14eCtx) _raf11df14eCond3() bool {
	return __ractx.v3 == nil
}
func (__ractx *_raf11df14eCtx) _raf11df14eStep5() {
	__ractx.v3 = FindBrowser
}
func (__ractx *_raf11df14eCtx) _raf11df14eThen4() {
	__ractx._raf11df14eStep5()
}
func (__ractx *_raf11df14eCtx) _raf11df14eIf2() {
	if __ractx._raf11df14eCond3() {
		__ractx._raf11df14eThen4()
	}
}
func (__ractx *_raf11df14eCtx) _raf11df14eStep6() {
	__ractx.v4 = __ractx.v0.LaunchBrowser
}
func (__ractx *_raf11df14eCtx) _raf11df14eCond8() bool {
	return __ractx.v4 == nil
}
func (__ractx *_raf11df14eCtx) _raf11df14eStep10() {
	__ractx.v4 = LaunchBrowser
}
func (__ractx *_raf11df14eCtx) _raf11df14eThen9() {
	__ractx._raf11df14eStep10()
}
func (__ractx *_raf11df14eCtx) _raf11df14eIf7() {
	if __ractx._raf11df14eCond8() {
		__ractx._raf11df14eThen9()
	}
}
func (__ractx *_raf11df14eCtx) _raf11df14eStep11() {
	__ractx.v5, __ractx.v6 = __ractx.v3()
}
func (__ractx *_raf11df14eCtx) _raf11df14eCond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raf11df14eCtx) _raf11df14eStep15() {
	fmt.Fprintln(__ractx.v2, "No Edge or Chrome found. Open the URL above in a browser.")
}
func (__ractx *_raf11df14eCtx) _raf11df14eThen14() {
	__ractx._raf11df14eStep15()
	{
		panic(_raf11df14eReturn)
	}
}
func (__ractx *_raf11df14eCtx) _raf11df14eIf12() {
	if __ractx._raf11df14eCond13() {
		__ractx._raf11df14eThen14()
	}
}
func (__ractx *_raf11df14eCtx) _raf11df14eCond17() bool {
	return __ractx.v7 != nil
}
