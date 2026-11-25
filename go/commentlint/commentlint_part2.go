package commentlint

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

func (__ractx *_rad19f4a51Ctx) _rad19f4a51If6() {
	if __ractx._rad19f4a51Cond7() {
		__ractx._rad19f4a51Then8()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Cond10() bool {
	return !__ractx.v5.IsDir()
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Then11() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("root path is not a directory: %s", __ractx.v3)
		panic(_rad19f4a51Return)
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51If9() {
	if __ractx._rad19f4a51Cond10() {
		__ractx._rad19f4a51Then11()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step12() {
	__ractx.v6 = make([]string, 0)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step13() {
	__ractx.v4 = filepath.WalkDir(__ractx.v3, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != __ractx.v3 && excludedDirs[entry.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		__ractx.v6 = append(__ractx.v6, path)
		return nil
	})
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Cond15() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Then16() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("failed to walk directory tree: %w", __ractx.v4)
		panic(_rad19f4a51Return)
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51If14() {
	if __ractx._rad19f4a51Cond15() {
		__ractx._rad19f4a51Then16()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step17() {
	sort.Strings(__ractx.v6)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step18() {
	__ractx.v7 = make([]Finding, 0)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51RangeValue20() {
	__ractx.t15 = __ractx.v6
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step22() {
	__ractx.v9, __ractx.v10 = os.ReadFile(__ractx.v8)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Cond24() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Then25() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("failed to read file %s: %w", __ractx.v8, __ractx.v10)
		panic(_rad19f4a51Return)
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51If23() {
	if __ractx._rad19f4a51Cond24() {
		__ractx._rad19f4a51Then25()
	}
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Step26() {
	__ractx.v11, __ractx.v10 = filepath.Rel(__ractx.v3, __ractx.v8)
}
func (__ractx *_rad19f4a51Ctx) _rad19f4a51Cond28() bool {
	return __ractx.v10 != nil
}
