package main

import (
	"path/filepath"
	"reassay/bash"
	"testing"
)

func TestResolveMount(t *testing.T) {
	__ractx := &_rae742950bCtx{v0: t}
	defer func() {
		value := recover()
		_rae742950bRecoverReturn(value)
	}()
	defer func() {
		_rae742950bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae742950bCtx struct {
	v0 *testing.T
	v1 string
	v2 bash.Mount
	v3 error
	v4 string
	v5 []struct {
		owner   string
		project string
		want    string
	}
	v6 struct {
		owner   string
		project string
		want    string
	}
	v7     error
	defers []func()
	t9     []struct {
		owner   string
		project string
		want    string
	}
}

func (__ractx *_rae742950bCtx) _rae742950bStep1() {
	__ractx.v1 = filepath.Join("work", "ReAssay")
	__ractx.v2, __ractx.v3 = resolveMount("alice", "proj", __ractx.v1)
}
func (__ractx *_rae742950bCtx) _rae742950bCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae742950bCtx) _rae742950bStep5() {
	__ractx.v0.Fatalf("resolveMount: %v", __ractx.v3)
}
func (__ractx *_rae742950bCtx) _rae742950bThen4() {
	__ractx._rae742950bStep5()
}
func (__ractx *_rae742950bCtx) _rae742950bIf2() {
	if __ractx._rae742950bCond3() {
		__ractx._rae742950bThen4()
	}
}
func (__ractx *_rae742950bCtx) _rae742950bCond7() bool {
	return __ractx.v2.Owner != "alice" || __ractx.v2.Project != "proj"
}
func (__ractx *_rae742950bCtx) _rae742950bStep9() {
	__ractx.v0.Fatalf("mount = %+v", __ractx.v2)
}
func (__ractx *_rae742950bCtx) _rae742950bThen8() {
	__ractx._rae742950bStep9()
}
func (__ractx *_rae742950bCtx) _rae742950bIf6() {
	if __ractx._rae742950bCond7() {
		__ractx._rae742950bThen8()
	}
}
func (__ractx *_rae742950bCtx) _rae742950bStep10() {
	__ractx.v2, __ractx.v3 = resolveMount("alice", "", __ractx.v1)
}
func (__ractx *_rae742950bCtx) _rae742950bCond12() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae742950bCtx) _rae742950bStep14() {
	__ractx.v0.Fatalf("resolveMount defaults: %v", __ractx.v3)
}
func (__ractx *_rae742950bCtx) _rae742950bThen13() {
	__ractx._rae742950bStep14()
}
func (__ractx *_rae742950bCtx) _rae742950bIf11() {
	if __ractx._rae742950bCond12() {
		__ractx._rae742950bThen13()
	}
}
