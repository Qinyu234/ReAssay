package commentlint

import (
	"fmt"
	"os"
	"path/filepath"
)

type Finding struct {
	Path   string
	Line   int
	Column int
	Text   string
}

var excludedDirs = map[string]bool{".git": true, ".tmp": true,
	".tools": true, ".scratch": true, ".reassay": true,
	"node_modules": true, "dist": true, "vendor": true, "archive": true}
var sourceExts = map[string]bool{".go": true, ".js": true,
	".ts": true, ".rs": true, ".c": true, ".java": true, ".py": true,
	".css": true, ".html": true, ".dfy": true, ".ps1": true}

func Scan(root string) (result1 []Finding, result2 error) {
	__ractx := &_rad19f4a51Ctx{v0: root}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rad19f4a51RecoverReturn(value)
	}()
	defer func() {
		_rad19f4a51RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad19f4a51Ctx struct {
	v0     string
	t1     []Finding
	t2     error
	v3     string
	v4     error
	v5     os.FileInfo
	v6     []string
	v7     []Finding
	v8     string
	v9     []byte
	v10    error
	v11    string
	v12    string
	v13    []Finding
	defers []func()
	t15    []string
	t16    string
}

func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step1() {
	__ractx.v3, __ractx.v4 = filepath.Abs(__ractx.v0)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("failed to resolve root directory: %w", __ractx.v4)
		panic(_rad19f4a51Return)
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51If2() {
	if __ractx._rad19f4a51Cond3() {
		__ractx._rad19f4a51Then4()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step5() {
	__ractx.v5, __ractx.v4 = os.Stat(__ractx.v3)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Cond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Then8() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("failed to stat root directory: %w", __ractx.v4)
		panic(_rad19f4a51Return)
	}
}
