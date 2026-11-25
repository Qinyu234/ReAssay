package shell

import (
	"os"
	"path/filepath"
	"runtime"
)

func platformBrowsers() []candidate {
	switch runtime.GOOS {
	case "windows":
		return windowsBrowsers()
	case "darwin":
		return darwinBrowsers()
	default:
		return lookPathBrowsers([]string{"microsoft-edge",
			"microsoft-edge-stable"}, []string{"google-chrome",
			"google-chrome-stable"}, []string{"chromium", "chromium-browser"})
	}
}
func windowsBrowsers() (result1 []candidate) {
	__ractx := &_rabbb963b4Ctx{}
	defer func() {
		value := recover()
		result1 = __ractx.t0
		_rabbb963b4RecoverReturn(value)
	}()
	defer func() {
		_rabbb963b4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabbb963b4Ctx struct {
	t0     []candidate
	v1     []candidate
	v2     map[string]bool
	v3     func(path string, label string)
	v4     []string
	v5     string
	v6     []string
	v7     string
	defers []func()
	t9     []string
	t10    []string
}

func (__ractx *_rabbb963b4Ctx) _rabbb963b4Step1() {
	__ractx.v2 = map[string]bool{}
	__ractx.v3 = func(path, label string) {
		if _raAny(func() bool {
			return path == ""
		}, func() bool {
			return __ractx.v2[path]
		}, func() bool {
			return !isFile(path)
		}) {
			return
		}
		__ractx.v2[path] = true
		__ractx.v1 = append(__ractx.v1, candidate{name: path, label: label})
	}
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Step2() {
	__ractx.v4 = []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA")}
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4RangeValue4() {
	__ractx.t9 = __ractx.v4
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Cond7() bool {
	return __ractx.v5 != ""
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Step9() {
	__ractx.v3(filepath.Join(__ractx.v5, "Microsoft", "Edge", "Application", "msedge.exe"), "Microsoft Edge")
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Then8() {
	__ractx._rabbb963b4Step9()
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4If6() {
	if __ractx._rabbb963b4Cond7() {
		__ractx._rabbb963b4Then8()
	}
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Loop5() {
	__ractx._rabbb963b4If6()
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Range3() {
	__ractx._rabbb963b4RangeValue4()
	for _, __ractx.v5 = range __ractx.t9 {
		if _rabbb963b4RunLoop(1, func() {
			__ractx._rabbb963b4Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Step10() {
	__ractx.v6 = []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA")}
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4RangeValue12() {
	__ractx.t10 = __ractx.v6
}
