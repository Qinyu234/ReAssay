package shell

import (
	"os"
	"path/filepath"
)

func appArgs(url string) ([]string, error) {
	dir, err := profileDir()
	if err != nil {
		return nil, err
	}
	return []string{"--app=" + url, "--window-size=1280,860", "--user-data-dir=" + dir, "--no-first-run"}, nil
}
func profileDir() (result1 string, result2 error) {
	__ractx := &_ra7de4af31Ctx{}
	defer func() {
		value := recover()
		result1 = __ractx.t0
		result2 = __ractx.t1
		_ra7de4af31RecoverReturn(value)
	}()
	defer func() {
		_ra7de4af31RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7de4af31Ctx struct {
	t0     string
	t1     error
	v2     string
	v3     string
	v4     error
	v5     string
	v6     error
	v7     string
	v8     error
	defers []func()
}

func (__ractx *_ra7de4af31Ctx) _ra7de4af31Step1() {
	__ractx.v2 = os.Getenv("REASSAY_HOME")
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Cond3() bool {
	return __ractx.v2 == ""
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Cond6() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31IfInit7() {
	__ractx.v3, __ractx.v4 = os.UserHomeDir()
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Step9() {
	__ractx.v2 = filepath.Join(__ractx.v3, ".reassay")
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Then8() {
	__ractx._ra7de4af31Step9()
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31If5() {
	__ractx._ra7de4af31IfInit7()
	if __ractx._ra7de4af31Cond6() {
		__ractx._ra7de4af31Then8()
		return
	} else {
		__ractx._ra7de4af31Else10()
	}
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Step11() {
	__ractx.v5, __ractx.v6 = os.Getwd()
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Cond13() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Step15() {
	__ractx.v5 = "."
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Then14() {
	__ractx._ra7de4af31Step15()
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31If12() {
	if __ractx._ra7de4af31Cond13() {
		__ractx._ra7de4af31Then14()
	}
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Step16() {
	__ractx.v2 = filepath.Join(__ractx.v5, ".reassay")
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Else10() {
	__ractx._ra7de4af31Step11()
	__ractx._ra7de4af31If12()
	__ractx._ra7de4af31Step16()
}
func (__ractx *_ra7de4af31Ctx) _ra7de4af31Then4() {
	__ractx._ra7de4af31If5()
}
