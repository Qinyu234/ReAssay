package bash

import (
	"path/filepath"
	"strings"
)

type resourceState struct {
	valid      bool
	head       string
	dirty      string
	images     string
	containers string
}

func effectKind(program string) (result1 string, result2 bool) {
	__ractx := &_ra56ce306Ctx{v0: program}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra56ce306RecoverReturn(value)
	}()
	defer func() {
		_ra56ce306RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra56ce306Ctx struct {
	v0     string
	t1     string
	t2     bool
	v3     string
	defers []func()
	t5     string
}

func (__ractx *_ra56ce306Ctx) _ra56ce306Step1() {
	__ractx.v3 = strings.ToLower(filepath.Base(__ractx.v0))
	__ractx.v3 = strings.TrimSuffix(__ractx.v3, ".exe")
}
func (__ractx *_ra56ce306Ctx) _ra56ce306Case3() bool {
	return __ractx.t5 == "git"
}
func (__ractx *_ra56ce306Ctx) _ra56ce306CaseBody4() {
	{
		__ractx.t1, __ractx.t2 = "git", true
		panic(_ra56ce306Return)
	}
}
func (__ractx *_ra56ce306Ctx) _ra56ce306Case5() bool {
	return _ra56ce306Any(func() bool {
		return __ractx.t5 == "docker"
	}, func() bool {
		return __ractx.t5 == "docker-compose"
	}, func() bool {
		return __ractx.t5 == "kubectl"
	}, func() bool {
		return __ractx.t5 == "helm"
	}, func() bool {
		return __ractx.t5 == "kind"
	}, func() bool {
		return __ractx.t5 == "k3s"
	})
}
func (__ractx *_ra56ce306Ctx) _ra56ce306CaseBody6() {
	{
		__ractx.t1, __ractx.t2 = "docker", true
		panic(_ra56ce306Return)
	}
}
func (__ractx *_ra56ce306Ctx) _ra56ce306Case7() bool {
	return __ractx.t5 == "curl"
}
func (__ractx *_ra56ce306Ctx) _ra56ce306CaseBody8() {
	{
		__ractx.t1, __ractx.t2 = "net", true
		panic(_ra56ce306Return)
	}
}
func (__ractx *_ra56ce306Ctx) _ra56ce306SwitchEnd9() {
}
func (__ractx *_ra56ce306Ctx) _ra56ce306Case10() {
	if __ractx._ra56ce306Case7() {
		__ractx._ra56ce306CaseBody8()
		return
	} else {
		__ractx._ra56ce306SwitchEnd9()
	}
}
func (__ractx *_ra56ce306Ctx) _ra56ce306Case11() {
	if __ractx._ra56ce306Case5() {
		__ractx._ra56ce306CaseBody6()
		return
	} else {
		__ractx._ra56ce306Case10()
	}
}
