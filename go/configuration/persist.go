package configuration

import (
	"encoding/json"
	"os"
	"sort"
)

func (s *Store) persistLocked() (result1 error) {
	__ractx := &_ra441a84ecCtx{v0: s}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra441a84ecRecoverReturn(value)
	}()
	defer func() {
		_ra441a84ecRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra441a84ecCtx struct {
	v0     *Store
	t1     error
	v2     []configurationRecord
	v3     *configurationRecord
	v4     configurationRecord
	v5     int
	v6     Revision
	v7     []byte
	v8     error
	v9     string
	v10    *os.File
	v11    string
	v12    error
	v13    error
	v14    error
	v15    error
	v16    error
	defers []func()
	t18    map[string]*configurationRecord
	t19    []Revision
}

func (__ractx *_ra441a84ecCtx) _ra441a84ecStep1() {
	__ractx.v2 = make([]configurationRecord, 0, len(__ractx.v0.configurations))
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecRangeValue3() {
	__ractx.t18 = __ractx.v0.configurations
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecStep5() {
	__ractx.v4 = configurationRecord{Configuration: __ractx.v3.Configuration,
		Revisions: make([]Revision, len(__ractx.v3.Revisions))}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecRangeValue7() {
	__ractx.t19 = __ractx.v3.Revisions
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecStep9() {
	__ractx.v4.Revisions[__ractx.v5] = cloneRevision(__ractx.v6)
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecLoop8() {
	__ractx._ra441a84ecStep9()
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecRange6() {
	__ractx._ra441a84ecRangeValue7()
	for __ractx.v5, __ractx.v6 = range __ractx.t19 {
		if _ra441a84ecRunLoop(2, func() {
			__ractx._ra441a84ecLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecStep10() {
	__ractx.v2 = append(__ractx.v2, __ractx.v4)
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecLoop4() {
	__ractx._ra441a84ecStep5()
	__ractx._ra441a84ecRange6()
	__ractx._ra441a84ecStep10()
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecRange2() {
	__ractx._ra441a84ecRangeValue3()
	for _, __ractx.v3 = range __ractx.t18 {
		if _ra441a84ecRunLoop(1, func() {
			__ractx._ra441a84ecLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra441a84ecCtx) _ra441a84ecStep11() {
	sort.Slice(__ractx.v2, func(i, j int) bool {
		if __ractx.v2[i].CreatedAt != __ractx.v2[j].CreatedAt {
			return __ractx.v2[i].CreatedAt < __ractx.v2[j].CreatedAt
		}
		return __ractx.v2[i].ID < __ractx.v2[j].ID
	})
	__ractx.v7, __ractx.v8 = json.MarshalIndent(storeFile{Configurations: __ractx.v2}, "", "  ")
}
