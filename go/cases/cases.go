package cases

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

func Load(dir string) (result1 Plan, result2 error) {
	__ractx := &_ra608bed2dCtx{v0: dir}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra608bed2dRecoverReturn(value)
	}()
	defer func() {
		_ra608bed2dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra608bed2dCtx struct {
	v0     string
	t1     Plan
	t2     error
	v3     []byte
	v4     error
	v5     Plan
	v6     *json.Decoder
	v7     error
	v8     any
	v9     error
	v10    error
	defers []func()
}

func (__ractx *_ra608bed2dCtx) _ra608bed2dStep1() {
	__ractx.v3, __ractx.v4 = os.ReadFile(filepath.Join(__ractx.v0, "case.json"))
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dThen4() {
	{
		__ractx.t1, __ractx.t2 = Plan{}, fmt.Errorf("%s: read case.json: %w", __ractx.v0, __ractx.v4)
		panic(_ra608bed2dReturn)
	}
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dIf2() {
	if __ractx._ra608bed2dCond3() {
		__ractx._ra608bed2dThen4()
	}
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dStep5() {
	__ractx.v6 = json.NewDecoder(bytes.NewReader(__ractx.v3))
	__ractx.v6.DisallowUnknownFields()
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dCond7() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dIfInit8() {
	__ractx.v7 = __ractx.v6.Decode(&__ractx.v5)
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dThen9() {
	{
		__ractx.t1, __ractx.t2 = Plan{}, fmt.Errorf("%s: decode case.json: %w", __ractx.v0, __ractx.v7)
		panic(_ra608bed2dReturn)
	}
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dIf6() {
	__ractx._ra608bed2dIfInit8()
	if __ractx._ra608bed2dCond7() {
		__ractx._ra608bed2dThen9()
	}
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dCond11() bool {
	return !errors.Is(__ractx.v9, io.EOF)
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dIfInit12() {
	__ractx.v9 = __ractx.v6.Decode(&__ractx.v8)
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dCond15() bool {
	return __ractx.v9 == nil
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dStep17() {
	__ractx.v9 = errors.New("multiple JSON values")
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dThen16() {
	__ractx._ra608bed2dStep17()
}
func (__ractx *_ra608bed2dCtx) _ra608bed2dIf14() {
	if __ractx._ra608bed2dCond15() {
		__ractx._ra608bed2dThen16()
	}
}
