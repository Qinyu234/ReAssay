package configuration

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

type Store struct {
	path           string
	mu             sync.RWMutex
	configurations map[string]*configurationRecord
}
type configurationRecord struct {
	Configuration
	Revisions []Revision `json:"revisions"`
}
type storeFile struct {
	Configurations []configurationRecord `json:"configurations"`
}

func Open(path string) (result1 *Store, result2 error) {
	__ractx := &_ra13a96e0fCtx{v0: path}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra13a96e0fRecoverReturn(value)
	}()
	defer func() {
		_ra13a96e0fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra13a96e0fCtx struct {
	v0     string
	t1     *Store
	t2     error
	v3     error
	v4     *Store
	v5     []byte
	v6     error
	v7     error
	v8     error
	v9     map[string]*configurationRecord
	defers []func()
}

func (__ractx *_ra13a96e0fCtx) _ra13a96e0fCond2() bool {
	return strings.TrimSpace(__ractx.v0) == ""
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fThen3() {
	{
		__ractx.t1, __ractx.t2 = nil, &ValidationError{Field: "path", Reason: "must not be empty"}
		panic(_ra13a96e0fReturn)
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIf1() {
	if __ractx._ra13a96e0fCond2() {
		__ractx._ra13a96e0fThen3()
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fCond5() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIfInit6() {
	__ractx.v3 = os.MkdirAll(filepath.Dir(__ractx.v0), 0o700)
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fThen7() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("configuration: create directory: %w", __ractx.v3)
		panic(_ra13a96e0fReturn)
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIf4() {
	__ractx._ra13a96e0fIfInit6()
	if __ractx._ra13a96e0fCond5() {
		__ractx._ra13a96e0fThen7()
	}
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fStep8() {
	__ractx.v4 = &Store{path: __ractx.v0, configurations: make(map[string]*configurationRecord)}
	__ractx.v5, __ractx.v6 = os.ReadFile(__ractx.v0)
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fCond10() bool {
	return errors.Is(__ractx.v6, fs.ErrNotExist)
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fCond13() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fIfInit14() {
	__ractx.v7 = __ractx.v4.persistLocked()
}
func (__ractx *_ra13a96e0fCtx) _ra13a96e0fThen15() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v7
		panic(_ra13a96e0fReturn)
	}
}
