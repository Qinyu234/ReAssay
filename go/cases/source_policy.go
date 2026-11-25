package cases

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"unicode/utf8"
)

var sourceExtensions = map[string]bool{".go": true, ".rs": true,
	".ts": true, ".mts": true, ".js": true, ".mjs": true, ".py": true, ".java": true}

func CheckSources(root string) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		return (&reassayLitf6b41395Capture{v0: root, v1: path,
			v2: entry, v3: walkErr}).reassayLitf6b41395(path, entry, walkErr)
	},
	)
}
func checkSourceFile(path, name string) (result1 error) {
	__ractx := &_ra4d407d85Ctx{v0: path, v1: name}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra4d407d85RecoverReturn(value)
	}()
	defer func() {
		_ra4d407d85RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4d407d85Ctx struct {
	v0     string
	v1     string
	t2     error
	v3     []byte
	v4     error
	v5     bool
	defers []func()
}

func (__ractx *_ra4d407d85Ctx) _ra4d407d85Step1() {
	__ractx.v3, __ractx.v4 = os.ReadFile(__ractx.v0)
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Then4() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra4d407d85Return)
	}
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85If2() {
	if __ractx._ra4d407d85Cond3() {
		__ractx._ra4d407d85Then4()
	}
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Cond6() bool {
	return !utf8.Valid(__ractx.v3)
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Then7() {
	{
		__ractx.t2 = fmt.Errorf("%s: file is not valid UTF-8", __ractx.v0)
		panic(_ra4d407d85Return)
	}
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85If5() {
	if __ractx._ra4d407d85Cond6() {
		__ractx._ra4d407d85Then7()
	}
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Cond9() bool {
	return hasHan(string(__ractx.v3))
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85Then10() {
	{
		__ractx.t2 = fmt.Errorf("%s: Chinese characters are not allowed", __ractx.v0)
		panic(_ra4d407d85Return)
	}
}
func (__ractx *_ra4d407d85Ctx) _ra4d407d85If8() {
	if __ractx._ra4d407d85Cond9() {
		__ractx._ra4d407d85Then10()
	}
}
