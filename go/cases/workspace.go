package cases

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry fs.DirEntry, walkErr error) error {
		return (&reassayLitdc0f635bCapture{v0: src, v1: dst, v2: path,
			v3: entry, v4: walkErr}).reassayLitdc0f635b(path, entry, walkErr)
	},
	)
}
func copyRegularFile(path, target string, entry fs.DirEntry) (result1 error) {
	__ractx := &_ra170c095aCtx{v0: path, v1: target, v2: entry}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra170c095aRecoverReturn(value)
	}()
	defer func() {
		_ra170c095aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra170c095aCtx struct {
	v0     string
	v1     string
	v2     fs.DirEntry
	t3     error
	v4     fs.FileInfo
	v5     error
	v6     []byte
	defers []func()
}

func (__ractx *_ra170c095aCtx) _ra170c095aStep1() {
	__ractx.v4, __ractx.v5 = __ractx.v2.Info()
}
func (__ractx *_ra170c095aCtx) _ra170c095aCond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra170c095aCtx) _ra170c095aThen4() {
	{
		__ractx.t3 = __ractx.v5
		panic(_ra170c095aReturn)
	}
}
func (__ractx *_ra170c095aCtx) _ra170c095aIf2() {
	if __ractx._ra170c095aCond3() {
		__ractx._ra170c095aThen4()
	}
}
func (__ractx *_ra170c095aCtx) _ra170c095aCond6() bool {
	return !__ractx.v4.Mode().IsRegular()
}
func (__ractx *_ra170c095aCtx) _ra170c095aThen7() {
	{
		__ractx.t3 = fmt.Errorf("non-regular file is not allowed: %s", __ractx.v0)
		panic(_ra170c095aReturn)
	}
}
func (__ractx *_ra170c095aCtx) _ra170c095aIf5() {
	if __ractx._ra170c095aCond6() {
		__ractx._ra170c095aThen7()
	}
}
func (__ractx *_ra170c095aCtx) _ra170c095aCond9() bool {
	return __ractx.v4.Size() > 2<<20
}
func (__ractx *_ra170c095aCtx) _ra170c095aThen10() {
	{
		__ractx.t3 = fmt.Errorf("fixture file exceeds 2 MiB: %s", __ractx.v0)
		panic(_ra170c095aReturn)
	}
}
func (__ractx *_ra170c095aCtx) _ra170c095aIf8() {
	if __ractx._ra170c095aCond9() {
		__ractx._ra170c095aThen10()
	}
}
func (__ractx *_ra170c095aCtx) _ra170c095aStep11() {
	__ractx.v6, __ractx.v5 = os.ReadFile(__ractx.v0)
}
