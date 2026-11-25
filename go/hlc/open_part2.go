package hlc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func (__ractx *_ra43d2760aCtx) _ra43d2760aCond17() bool {
	return __ractx.v1 == ""
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aThen18() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v6, nil
		panic(_ra43d2760aReturn)
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aIf16() {
	if __ractx._ra43d2760aCond17() {
		__ractx._ra43d2760aThen18()
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aStep19() {
	__ractx.v7, __ractx.v8 = os.ReadFile(__ractx.v1)
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aCond21() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aCond24() bool {
	return errors.Is(__ractx.v8, os.ErrNotExist)
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aThen25() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v6, nil
		panic(_ra43d2760aReturn)
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aIf23() {
	if __ractx._ra43d2760aCond24() {
		__ractx._ra43d2760aThen25()
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aThen22() {
	__ractx._ra43d2760aIf23()
	{
		__ractx.t3, __ractx.t4 = nil, fmt.Errorf("hlc: read state %s: %w", __ractx.v1, __ractx.v8)
		panic(_ra43d2760aReturn)
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aIf20() {
	if __ractx._ra43d2760aCond21() {
		__ractx._ra43d2760aThen22()
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aCond27() bool {
	return len(bytes.TrimSpace(__ractx.v7)) == 0
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aThen28() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v6, nil
		panic(_ra43d2760aReturn)
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aIf26() {
	if __ractx._ra43d2760aCond27() {
		__ractx._ra43d2760aThen28()
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aCond30() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aIfInit31() {
	__ractx.v10 = json.Unmarshal(__ractx.v7, &__ractx.v9)
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aThen32() {
	{
		__ractx.t3, __ractx.t4 = nil, fmt.Errorf("hlc: parse state %s: %w", __ractx.v1, __ractx.v10)
		panic(_ra43d2760aReturn)
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aIf29() {
	__ractx._ra43d2760aIfInit31()
	if __ractx._ra43d2760aCond30() {
		__ractx._ra43d2760aThen32()
	}
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aStep33() {
	__ractx.v6.wall = __ractx.v9.Wall
}
func (__ractx *_ra43d2760aCtx) _ra43d2760aStep34() {
	__ractx.v6.counter = __ractx.v9.Counter
}
