package persona

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Open(path string) (result1 *Catalog, result2 error) {
	__ractx := &_ra82c906faCtx{v0: path}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra82c906faRecoverReturn(value)
	}()
	defer func() {
		_ra82c906faRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra82c906faCtx struct {
	v0     string
	t1     *Catalog
	t2     error
	v3     string
	v4     error
	v5     error
	v6     *Catalog
	v7     []byte
	v8     error
	v9     error
	v10    storedCatalog
	v11    error
	v12    error
	defers []func()
}

func (__ractx *_ra82c906faCtx) _ra82c906faCond2() bool {
	return strings.TrimSpace(__ractx.v0) == ""
}
func (__ractx *_ra82c906faCtx) _ra82c906faStep4() {
	__ractx.v0 = DefaultPath
}
func (__ractx *_ra82c906faCtx) _ra82c906faThen3() {
	__ractx._ra82c906faStep4()
}
func (__ractx *_ra82c906faCtx) _ra82c906faIf1() {
	if __ractx._ra82c906faCond2() {
		__ractx._ra82c906faThen3()
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faStep5() {
	__ractx.v3, __ractx.v4 = filepath.Abs(__ractx.v0)
}
func (__ractx *_ra82c906faCtx) _ra82c906faCond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra82c906faCtx) _ra82c906faThen8() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("persona: failed to resolve path: %w", __ractx.v4)
		panic(_ra82c906faReturn)
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faIf6() {
	if __ractx._ra82c906faCond7() {
		__ractx._ra82c906faThen8()
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faCond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra82c906faCtx) _ra82c906faIfInit11() {
	__ractx.v5 = os.MkdirAll(filepath.Dir(__ractx.v3), 0o700)
}
func (__ractx *_ra82c906faCtx) _ra82c906faThen12() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("persona: failed to create directory: %w", __ractx.v5)
		panic(_ra82c906faReturn)
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faIf9() {
	__ractx._ra82c906faIfInit11()
	if __ractx._ra82c906faCond10() {
		__ractx._ra82c906faThen12()
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faStep13() {
	__ractx.v6 = &Catalog{path: __ractx.v3, skills: make(map[string][]Skill), personas: make(map[string][]Persona)}
	__ractx.v7, __ractx.v4 = os.ReadFile(__ractx.v3)
}
func (__ractx *_ra82c906faCtx) _ra82c906faCond15() bool {
	return __ractx.v4 != nil && !errors.Is(__ractx.v4, os.ErrNotExist)
}
