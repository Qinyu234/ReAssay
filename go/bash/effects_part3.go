package bash

import (
	"context"
	"strings"
)

type _ra3ab42009Ctx struct {
	v0     context.Context
	v1     string
	v2     string
	t3     resourceState
	v4     resourceState
	v5     string
	v6     bool
	v7     string
	v8     bool
	v9     resourceState
	v10    string
	v11    bool
	v12    string
	v13    bool
	defers []func()
	t15    string
}

func (__ractx *_ra3ab42009Ctx) _ra3ab42009Case2() bool {
	return __ractx.t15 == "git"
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Step4() {
	__ractx.v4 = resourceState{}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Cond6() bool {
	return __ractx.v6
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009IfInit7() {
	__ractx.v5, __ractx.v6 = runObserve(__ractx.v0, __ractx.v2, "git", "-C", __ractx.v2, "status", "--porcelain")
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Step9() {
	__ractx.v4.valid = true
	__ractx.v4.dirty = __ractx.v5
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Then8() {
	__ractx._ra3ab42009Step9()
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009If5() {
	__ractx._ra3ab42009IfInit7()
	if __ractx._ra3ab42009Cond6() {
		__ractx._ra3ab42009Then8()
	}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Cond11() bool {
	return __ractx.v8
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009IfInit12() {
	__ractx.v7, __ractx.v8 = runObserve(__ractx.v0, __ractx.v2, "git", "-C", __ractx.v2, "rev-parse", "HEAD")
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Step14() {
	__ractx.v4.head = strings.TrimSpace(__ractx.v7)
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Then13() {
	__ractx._ra3ab42009Step14()
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009If10() {
	__ractx._ra3ab42009IfInit12()
	if __ractx._ra3ab42009Cond11() {
		__ractx._ra3ab42009Then13()
	}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009CaseBody3() {
	__ractx._ra3ab42009Step4()
	__ractx._ra3ab42009If5()
	__ractx._ra3ab42009If10()
	{
		__ractx.t3 = __ractx.v4
		panic(_ra3ab42009Return)
	}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Case15() bool {
	return __ractx.t15 == "docker"
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Step17() {
	__ractx.v9 = resourceState{}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Cond19() bool {
	return __ractx.v11
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009IfInit20() {
	__ractx.v10, __ractx.v11 = runObserve(__ractx.v0, __ractx.v2,
		"docker", "images", "--format", "{{.ID}} {{.Repository}}:{{.Tag}}")
}
