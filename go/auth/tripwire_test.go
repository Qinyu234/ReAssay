package auth

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

var tripwireGrant = regexp.MustCompile(`\bGrant\b`)
var tripwirePartRE = regexp.MustCompile(`_part\d+`)
var tripwireExcludedDirs = map[string]bool{
	".tmp": true, ".tools": true, ".scratch": true, ".reassay": true,
	"node_modules": true, "dist": true, "vendor": true,
}
var tripwireWhitelist = map[string]string{"auth/auth.go": "definition of Grant itself",
	"auth/auth_test.go":     "in-package tests need to construct root rights",
	"auth/external_test.go": "external tests demonstrate user-side calls",
	"auth/tripwire_test.go": "the tripwire itself must contain matching samples; test file" +
		"s are not part of production builds",
	"perm/perm.go":                 "perm is the capability wrapper around auth and the only production call site",
	"perm/perm_test.go":            "perm tests need to construct capabilities and out-of-bounds samples",
	"executor/operation.go":        "production default per-session local capability; the only execution path Grant",
	"executor/permission_test.go":  "tests need to construct capabilities and denial samples",
	"mcpserver/permission_test.go": "tests need to construct capabilities and denial samples"}

func tripwireFind(source string) []string {
	var hits []string
	for i, line := range strings.Split(source, "\n") {
		if tripwireGrant.MatchString(line) {
			hits = append(hits, fmt.Sprintf("%d: %s", i+1, strings.TrimSpace(line)))
		}
	}
	return hits
}
func TestTripwireGrantReferences(t *testing.T) {
	__ractx := &_rac8e6f9daCtx{v0: t}
	defer func() {
		value := recover()
		_rac8e6f9daRecoverReturn(value)
	}()
	defer func() {
		_rac8e6f9daRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac8e6f9daCtx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     error
	v4     string
	v5     error
	v6     error
	defers []func()
	t8     map[string]string
}

func (__ractx *_rac8e6f9daCtx) _rac8e6f9daStep1() {
	_, __ractx.v1, _, _ = runtime.Caller(0)
	__ractx.v2 = filepath.Dir(__ractx.v1)
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daCond5() bool {
	return __ractx.v3 == nil
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daIfInit6() {
	_, __ractx.v3 = os.Stat(filepath.Join(__ractx.v2, "go.mod"))
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daThen7() {
	panic(_rac8e6f9daLoop{id: 1, breakLoop: true})
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daIf4() {
	__ractx._rac8e6f9daIfInit6()
	if __ractx._rac8e6f9daCond5() {
		__ractx._rac8e6f9daThen7()
	}
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daCond9() bool {
	return filepath.Dir(__ractx.v2) == __ractx.v2
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daStep11() {
	__ractx.v0.Fatalf("no go.mod found walking up from %s", __ractx.v1)
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daThen10() {
	__ractx._rac8e6f9daStep11()
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daIf8() {
	if __ractx._rac8e6f9daCond9() {
		__ractx._rac8e6f9daThen10()
	}
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daStep12() {
	__ractx.v2 = filepath.Dir(__ractx.v2)
}
func (__ractx *_rac8e6f9daCtx) _rac8e6f9daLoop3() {
	__ractx._rac8e6f9daIf4()
	__ractx._rac8e6f9daIf8()
	__ractx._rac8e6f9daStep12()
}
