package world

import (
	"encoding/json"
	"fmt"
	"strings"
)

func (__ractx *_ra380c9aeCtx) _ra380c9aeCond17() bool {
	return __ractx.v1
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeThen18() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("chain ends with an incomplete trailing line; refusing to read")
		panic(_ra380c9aeReturn)
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeIf16() {
	if __ractx._ra380c9aeCond17() {
		__ractx._ra380c9aeThen18()
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeStep19() {
	__ractx.v8 = strings.LastIndexByte(__ractx.v6, '\n')
	__ractx.v7 = __ractx.v6[:__ractx.v8+1]
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeThen15() {
	__ractx._ra380c9aeIf16()
	__ractx._ra380c9aeStep19()
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeIf13() {
	if __ractx._ra380c9aeCond14() {
		__ractx._ra380c9aeThen15()
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeCond21() bool {
	return __ractx.v7 == ""
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeThen22() {
	{
		__ractx.t2, __ractx.t3 = nil, nil
		panic(_ra380c9aeReturn)
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeIf20() {
	if __ractx._ra380c9aeCond21() {
		__ractx._ra380c9aeThen22()
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeStep23() {
	__ractx.v9 = strings.Split(strings.TrimSuffix(__ractx.v7, "\n"), "\n")
	__ractx.v10 = make([]Record, 0, len(__ractx.v9))
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeRangeValue25() {
	__ractx.t16 = __ractx.v9
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeCond28() bool {
	return __ractx.v14 != nil
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeIfInit29() {
	__ractx.v14 = json.Unmarshal([]byte(__ractx.v12), &__ractx.v13)
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeThen30() {
	{
		__ractx.t2, __ractx.t3 = nil,
			fmt.Errorf("chain record %d could not be read (records must be JSONL and"+" each must be complete): %w",
				__ractx.v11+1, __ractx.v14)
		panic(_ra380c9aeReturn)
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeIf27() {
	__ractx._ra380c9aeIfInit29()
	if __ractx._ra380c9aeCond28() {
		__ractx._ra380c9aeThen30()
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeCond32() bool {
	return __ractx.v13.Hash == ""
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeThen33() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("%w: record %d (seq %d)", ErrLegacyChain, __ractx.v11+1, __ractx.v13.Seq)
		panic(_ra380c9aeReturn)
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeIf31() {
	if __ractx._ra380c9aeCond32() {
		__ractx._ra380c9aeThen33()
	}
}
func (__ractx *_ra380c9aeCtx) _ra380c9aeStep34() {
	__ractx.v10 = append(__ractx.v10, __ractx.v13)
}
