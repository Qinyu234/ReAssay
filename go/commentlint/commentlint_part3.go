package commentlint

import (
	"path/filepath"
	"strings"
)

func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step30() {
	__ractx.v11 = __ractx.v8
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Then29() {
	__ractx._rad19f4a51Step30()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51If27() {
	if __ractx._rad19f4a51Cond28() {
		__ractx._rad19f4a51Then29()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step31() {
	__ractx.v11 = filepath.ToSlash(__ractx.v11)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step32() {
	__ractx.v12 = strings.ToLower(filepath.Ext(__ractx.v8))
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Cond34() bool {
	return sourceExts[__ractx.v12]
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case37() bool {
	return __ractx.t16 == ".go"
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step39() {
	__ractx.v13, __ractx.v10 = scanGo(__ractx.v11, __ractx.v9)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Cond41() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Then42() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v10
		panic(_rad19f4a51Return)
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51If40() {
	if __ractx._rad19f4a51Cond41() {
		__ractx._rad19f4a51Then42()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51CaseBody38() {
	__ractx._rad19f4a51Step39()
	__ractx._rad19f4a51If40()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case43() bool {
	return _rad19f4a51Any(func() bool {
		return __ractx.t16 == ".js"
	}, func() bool {
		return __ractx.t16 == ".ts"
	})
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step45() {
	__ractx.v13 = scanJS(__ractx.v11, __ractx.v9)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51CaseBody44() {
	__ractx._rad19f4a51Step45()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case46() bool {
	return _rad19f4a51Any(func() bool {
		return __ractx.t16 == ".c"
	}, func() bool {
		return __ractx.t16 == ".java"
	}, func() bool {
		return __ractx.t16 == ".rs"
	})
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step48() {
	__ractx.v13 = scanCLike(__ractx.v11, __ractx.v9)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51CaseBody47() {
	__ractx._rad19f4a51Step48()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Case49() bool {
	return __ractx.t16 == ".py"
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step51() {
	__ractx.v13 = scanPython(__ractx.v11, __ractx.v9)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51CaseBody50() {
	__ractx._rad19f4a51Step51()
}
