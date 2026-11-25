package cases

import (
	"io/fs"
	"path/filepath"
)

func sourceFileCount(root string) (int, error) {
	count := 0
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != root && excludedDirectory(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if sourceExtensions[filepath.Ext(entry.Name())] {
			count++
		}
		return nil
	})
	return count, err
}
func ensureNoGoComments(root string) (result1 error) {
	__ractx := &_ra2485ecbbCtx{v0: root}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra2485ecbbRecoverReturn(value)
	}()
	defer func() {
		_ra2485ecbbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2485ecbbCtx struct {
	v0     string
	t1     error
	v2     []string
	v3     error
	v4     string
	v5     error
	defers []func()
	t7     []string
}

func (__ractx *_ra2485ecbbCtx) _ra2485ecbbStep1() {
	__ractx.v3 = filepath.WalkDir(__ractx.v0, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if path != __ractx.v0 && excludedDirectory(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(entry.Name()) == ".go" {
			__ractx.v2 = append(__ractx.v2, path)
		}
		return nil
	})
}
func (__ractx *_ra2485ecbbCtx) _ra2485ecbbCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2485ecbbCtx) _ra2485ecbbThen4() {
	{
		__ractx.t1 = __ractx.v3
		panic(_ra2485ecbbReturn)
	}
}
func (__ractx *_ra2485ecbbCtx) _ra2485ecbbIf2() {
	if __ractx._ra2485ecbbCond3() {
		__ractx._ra2485ecbbThen4()
	}
}
func (__ractx *_ra2485ecbbCtx) _ra2485ecbbRangeValue6() {
	__ractx.t7 = __ractx.v2
}
func (__ractx *_ra2485ecbbCtx) _ra2485ecbbCond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra2485ecbbCtx) _ra2485ecbbIfInit10() {
	__ractx.v5 = checkGoComments(__ractx.v4)
}
func (__ractx *_ra2485ecbbCtx) _ra2485ecbbThen11() {
	{
		__ractx.t1 = __ractx.v5
		panic(_ra2485ecbbReturn)
	}
}
func (__ractx *_ra2485ecbbCtx) _ra2485ecbbIf8() {
	__ractx._ra2485ecbbIfInit10()
	if __ractx._ra2485ecbbCond9() {
		__ractx._ra2485ecbbThen11()
	}
}
