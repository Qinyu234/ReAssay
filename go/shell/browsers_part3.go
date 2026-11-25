package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func _rabbb963b4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func darwinBrowsers() []candidate {
	home, _ := os.UserHomeDir()
	var out []candidate
	seen := map[string]bool{}
	add := func(path, label string) {
		if _raAny(func() bool {
			return path == ""
		}, func() bool {
			return seen[path]
		}, func() bool {
			return !isFile(path)
		}) {
			return
		}
		seen[path] = true
		out = append(out, candidate{name: path, label: label})
	}
	for _, root := range []string{"/Applications", filepath.Join(home, "Applications")} {
		if root == "" {
			continue
		}
		add(filepath.Join(root, "Microsoft Edge.app", "Contents", "MacOS", "Microsoft Edge"), "Microsoft Edge")
		add(filepath.Join(root, "Google Chrome.app", "Contents", "MacOS", "Google Chrome"), "Google Chrome")
		add(filepath.Join(root, "Chromium.app", "Contents", "MacOS", "Chromium"), "Chromium")
	}
	return out
}
func lookPathBrowsers(groups ...[]string) (result1 []candidate) {
	__ractx := &_raf6789021Ctx{v0: groups}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_raf6789021RecoverReturn(value)
	}()
	defer func() {
		_raf6789021RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf6789021Ctx struct {
	v0     [][]string
	t1     []candidate
	v2     []candidate
	v3     []string
	v4     string
	v5     string
	v6     error
	v7     string
	defers []func()
	t9     [][]string
	t10    []string
}

func (__ractx *_raf6789021Ctx) _raf6789021RangeValue2() {
	__ractx.t9 = __ractx.v0
}
func (__ractx *_raf6789021Ctx) _raf6789021RangeValue5() {
	__ractx.t10 = __ractx.v3
}
func (__ractx *_raf6789021Ctx) _raf6789021Step7() {
	__ractx.v5, __ractx.v6 = exec.LookPath(__ractx.v4)
}
func (__ractx *_raf6789021Ctx) _raf6789021Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raf6789021Ctx) _raf6789021Then10() {
	panic(_raf6789021Loop{id: 2, breakLoop: false})
}
func (__ractx *_raf6789021Ctx) _raf6789021If8() {
	if __ractx._raf6789021Cond9() {
		__ractx._raf6789021Then10()
	}
}
func (__ractx *_raf6789021Ctx) _raf6789021Step11() {
	__ractx.v7 = __ractx.v4
}
func (__ractx *_raf6789021Ctx) _raf6789021Case13() bool {
	return strings.Contains(__ractx.v4, "edge")
}
func (__ractx *_raf6789021Ctx) _raf6789021Step15() {
	__ractx.v7 = "Microsoft Edge"
}
func (__ractx *_raf6789021Ctx) _raf6789021CaseBody14() {
	__ractx._raf6789021Step15()
}
func (__ractx *_raf6789021Ctx) _raf6789021Case16() bool {
	return strings.Contains(__ractx.v4, "chrome")
}
func (__ractx *_raf6789021Ctx) _raf6789021Step18() {
	__ractx.v7 = "Google Chrome"
}
