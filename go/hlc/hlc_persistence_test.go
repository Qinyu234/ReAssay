package hlc

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRestartFromDisk(t *testing.T) {
	__ractx := &_ra3996bbeeCtx{v0: t}
	defer func() {
		value := recover()
		_ra3996bbeeRecoverReturn(value)
	}()
	defer func() {
		_ra3996bbeeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3996bbeeCtx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     *Clock
	v4     error
	v5     Stamp
	v6     error
	v7     *Clock
	v8     Stamp
	v9     Stamp
	v10    []os.DirEntry
	v11    []string
	v12    os.DirEntry
	defers []func()
	t14    []os.DirEntry
}

func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
	__ractx.v2 = filepath.Join(__ractx.v1, "hlc.json")
	__ractx.v3, __ractx.v4 = New("node-a", __ractx.v2)
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep5() {
	__ractx.v0.Fatalf("initial New failed: %v", __ractx.v4)
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeThen4() {
	__ractx._ra3996bbeeStep5()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeIf2() {
	if __ractx._ra3996bbeeCond3() {
		__ractx._ra3996bbeeThen4()
	}
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep6() {
	__ractx.v3.now = func() time.Time {
		return time.UnixMilli(7000)
	}
	__ractx.v5 = __ractx.v3.Now()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeCond8() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeIfInit9() {
	__ractx.v6 = __ractx.v3.Save()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep11() {
	__ractx.v0.Fatalf("Save failed: %v", __ractx.v6)
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeThen10() {
	__ractx._ra3996bbeeStep11()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeIf7() {
	__ractx._ra3996bbeeIfInit9()
	if __ractx._ra3996bbeeCond8() {
		__ractx._ra3996bbeeThen10()
	}
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep12() {
	__ractx.v7, __ractx.v4 = New("node-a", __ractx.v2)
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeCond14() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeStep16() {
	__ractx.v0.Fatalf("New after restart failed: %v", __ractx.v4)
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeThen15() {
	__ractx._ra3996bbeeStep16()
}
func (__ractx *_ra3996bbeeCtx) _ra3996bbeeIf13() {
	if __ractx._ra3996bbeeCond14() {
		__ractx._ra3996bbeeThen15()
	}
}
