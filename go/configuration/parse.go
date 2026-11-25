package configuration

import (
	"bytes"
	"encoding/json"
	"fmt"
)

func parseStore(raw []byte) (result1 map[string]*configurationRecord, result2 error) {
	__ractx := &_rad6270603Ctx{v0: raw}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_rad6270603RecoverReturn(value)
	}()
	defer func() {
		_rad6270603RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rad6270603Ctx struct {
	v0     []byte
	t1     map[string]*configurationRecord
	t2     error
	v3     map[string]*configurationRecord
	v4     []byte
	v5     storeFile
	v6     error
	v7     configurationRecord
	v8     bool
	v9     error
	v10    []Revision
	v11    int
	v12    Revision
	v13    error
	v14    *configurationRecord
	defers []func()
	t16    []configurationRecord
	t17    []Revision
}

func (__ractx *_rad6270603Ctx) _rad6270603Step1() {
	__ractx.v3 = make(map[string]*configurationRecord)
}
func (__ractx *_rad6270603Ctx) _rad6270603Cond3() bool {
	return len(__ractx.v4) == 0 || __ractx.v4[0] != '{'
}
func (__ractx *_rad6270603Ctx) _rad6270603IfInit4() {
	__ractx.v4 = bytes.TrimSpace(__ractx.v0)
}
func (__ractx *_rad6270603Ctx) _rad6270603Then5() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("configuration: corrupt store: expected object")
		panic(_rad6270603Return)
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603If2() {
	__ractx._rad6270603IfInit4()
	if __ractx._rad6270603Cond3() {
		__ractx._rad6270603Then5()
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603Cond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rad6270603Ctx) _rad6270603IfInit8() {
	__ractx.v6 = json.Unmarshal(__ractx.v0, &__ractx.v5)
}
func (__ractx *_rad6270603Ctx) _rad6270603Then9() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("configuration: corrupt store: %w", __ractx.v6)
		panic(_rad6270603Return)
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603If6() {
	__ractx._rad6270603IfInit8()
	if __ractx._rad6270603Cond7() {
		__ractx._rad6270603Then9()
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603RangeValue11() {
	__ractx.t16 = __ractx.v5.Configurations
}
func (__ractx *_rad6270603Ctx) _rad6270603Cond14() bool {
	return __ractx.v7.ID == ""
}
func (__ractx *_rad6270603Ctx) _rad6270603Then15() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("configuration: corrupt store: empty configuration id")
		panic(_rad6270603Return)
	}
}
func (__ractx *_rad6270603Ctx) _rad6270603If13() {
	if __ractx._rad6270603Cond14() {
		__ractx._rad6270603Then15()
	}
}
