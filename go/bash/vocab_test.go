package bash

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func semanticsDoc(t *testing.T) string {
	t.Helper()
	path := filepath.Join("..", "..", "docs", "ARCHITECTURE.md")
	bytes, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read the semantics document: %v", err)
	}
	return string(bytes)
}
func documented(doc, name string) (result1 bool) {
	__ractx := &_ra85bc878eCtx{v0: doc, v1: name}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra85bc878eRecoverReturn(value)
	}()
	defer func() {
		_ra85bc878eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra85bc878eCtx struct {
	v0     string
	v1     string
	t2     bool
	v3     string
	v4     []string
	v5     int
	v6     string
	defers []func()
	t8     []string
	t9     []string
}

func (__ractx *_ra85bc878eCtx) _ra85bc878eCond2() bool {
	return strings.Contains(__ractx.v0, "`"+__ractx.v1+"`")
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eThen3() {
	{
		__ractx.t2 = true
		panic(_ra85bc878eReturn)
	}
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eIf1() {
	if __ractx._ra85bc878eCond2() {
		__ractx._ra85bc878eThen3()
	}
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eRangeValue5() {
	__ractx.t8 = strings.Split(__ractx.v0, "\n")
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eCond8() bool {
	return !strings.Contains(__ractx.v3, "`")
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eThen9() {
	panic(_ra85bc878eLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eIf7() {
	if __ractx._ra85bc878eCond8() {
		__ractx._ra85bc878eThen9()
	}
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eStep10() {
	__ractx.v4 = strings.Split(__ractx.v3, "`")
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eInit12() {
	__ractx.v5 = 1
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eCond13() bool {
	return __ractx.v5 < len(__ractx.v4)
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eRangeValue16() {
	__ractx.t9 = strings.Fields(__ractx.v4[__ractx.v5])
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eCond19() bool {
	return __ractx.v6 == __ractx.v1
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eThen20() {
	{
		__ractx.t2 = true
		panic(_ra85bc878eReturn)
	}
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eIf18() {
	if __ractx._ra85bc878eCond19() {
		__ractx._ra85bc878eThen20()
	}
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eLoop17() {
	__ractx._ra85bc878eIf18()
}
