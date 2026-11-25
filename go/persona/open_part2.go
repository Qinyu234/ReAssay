package persona

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func (__ractx *_ra82c906faCtx) _ra82c906faThen16() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("persona: failed to read catalog file: %w", __ractx.v4)
		panic(_ra82c906faReturn)
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faIf14() {
	if __ractx._ra82c906faCond15() {
		__ractx._ra82c906faThen16()
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faCond18() bool {
	return errors.Is(__ractx.v4, os.ErrNotExist) || len(bytes.TrimSpace(__ractx.v7)) == 0
}
func (__ractx *_ra82c906faCtx) _ra82c906faStep20() {
	__ractx.v6.seed()
}
func (__ractx *_ra82c906faCtx) _ra82c906faCond22() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra82c906faCtx) _ra82c906faIfInit23() {
	__ractx.v8 = __ractx.v6.saveLocked()
}
func (__ractx *_ra82c906faCtx) _ra82c906faThen24() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v8
		panic(_ra82c906faReturn)
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faIf21() {
	__ractx._ra82c906faIfInit23()
	if __ractx._ra82c906faCond22() {
		__ractx._ra82c906faThen24()
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faThen19() {
	__ractx._ra82c906faStep20()
	__ractx._ra82c906faIf21()
	{
		__ractx.t1, __ractx.t2 = __ractx.v6, nil
		panic(_ra82c906faReturn)
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faIf17() {
	if __ractx._ra82c906faCond18() {
		__ractx._ra82c906faThen19()
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faCond26() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra82c906faCtx) _ra82c906faIfInit27() {
	__ractx.v9 = os.Chmod(__ractx.v3, 0o600)
}
func (__ractx *_ra82c906faCtx) _ra82c906faThen28() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("persona: failed to set catalog file permissions: %w", __ractx.v9)
		panic(_ra82c906faReturn)
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faIf25() {
	__ractx._ra82c906faIfInit27()
	if __ractx._ra82c906faCond26() {
		__ractx._ra82c906faThen28()
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faCond30() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra82c906faCtx) _ra82c906faIfInit31() {
	__ractx.v11 = json.Unmarshal(__ractx.v7, &__ractx.v10)
}
func (__ractx *_ra82c906faCtx) _ra82c906faThen32() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("persona: catalog file is not valid JSON: %w", __ractx.v11)
		panic(_ra82c906faReturn)
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faIf29() {
	__ractx._ra82c906faIfInit31()
	if __ractx._ra82c906faCond30() {
		__ractx._ra82c906faThen32()
	}
}
func (__ractx *_ra82c906faCtx) _ra82c906faCond34() bool {
	return __ractx.v10.Version > storageVersion
}
