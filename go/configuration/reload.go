package configuration

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

func (s *Store) Reload() (result1 error) {
	__ractx := &_ra9f238ebbCtx{v0: s}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra9f238ebbRecoverReturn(value)
	}()
	defer func() {
		_ra9f238ebbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9f238ebbCtx struct {
	v0     *Store
	t1     error
	v2     []byte
	v3     error
	v4     map[string]*configurationRecord
	defers []func()
}

func (__ractx *_ra9f238ebbCtx) _ra9f238ebbStep1() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbStep2() {
	__ractx.v2, __ractx.v3 = os.ReadFile(__ractx.v0.path)
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbCond4() bool {
	return errors.Is(__ractx.v3, fs.ErrNotExist)
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbStep6() {
	__ractx.v0.configurations = make(map[string]*configurationRecord)
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbThen5() {
	__ractx._ra9f238ebbStep6()
	{
		__ractx.t1 = nil
		panic(_ra9f238ebbReturn)
	}
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbIf3() {
	if __ractx._ra9f238ebbCond4() {
		__ractx._ra9f238ebbThen5()
	}
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbThen9() {
	{
		__ractx.t1 = fmt.Errorf("configuration: read store: %w", __ractx.v3)
		panic(_ra9f238ebbReturn)
	}
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbIf7() {
	if __ractx._ra9f238ebbCond8() {
		__ractx._ra9f238ebbThen9()
	}
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbCond11() bool {
	return len(bytes.TrimSpace(__ractx.v2)) == 0
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbStep13() {
	__ractx.v0.configurations = make(map[string]*configurationRecord)
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbThen12() {
	__ractx._ra9f238ebbStep13()
	{
		__ractx.t1 = nil
		panic(_ra9f238ebbReturn)
	}
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbIf10() {
	if __ractx._ra9f238ebbCond11() {
		__ractx._ra9f238ebbThen12()
	}
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbStep14() {
	__ractx.v4, __ractx.v3 = parseStore(__ractx.v2)
}
func (__ractx *_ra9f238ebbCtx) _ra9f238ebbCond16() bool {
	return __ractx.v3 != nil
}
