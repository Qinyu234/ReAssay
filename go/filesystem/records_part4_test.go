package filesystem

import (
	"context"
	"os"
	"strings"
)

func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep13() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deThen12() {
	__ractx._ra6ff7c9deStep13()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIf9() {
	__ractx._ra6ff7c9deIfInit11()
	if __ractx._ra6ff7c9deCond10() {
		__ractx._ra6ff7c9deThen12()
	}
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deCond15() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIfInit16() {
	__ractx.v8 = os.Mkdir(__ractx.v4, 0o755)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep18() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deThen17() {
	__ractx._ra6ff7c9deStep18()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIf14() {
	__ractx._ra6ff7c9deIfInit16()
	if __ractx._ra6ff7c9deCond15() {
		__ractx._ra6ff7c9deThen17()
	}
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep19() {
	__ractx.v9 = __ractx.v1.Run(context.Background(), "echo hi > a.txt", "call-clock")
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deCond21() bool {
	return __ractx.v9.Err == nil || !strings.Contains(__ractx.v9.Err.Error(), "clock")
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep23() {
	__ractx.v0.Fatalf("continued even though the clock could not be saved: %+v", __ractx.v9)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deThen22() {
	__ractx._ra6ff7c9deStep23()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIf20() {
	if __ractx._ra6ff7c9deCond21() {
		__ractx._ra6ff7c9deThen22()
	}
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep24() {
	__ractx.v10, __ractx.v6 = __ractx.v3.Records()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deCond26() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep28() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deThen27() {
	__ractx._ra6ff7c9deStep28()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIf25() {
	if __ractx._ra6ff7c9deCond26() {
		__ractx._ra6ff7c9deThen27()
	}
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deCond30() bool {
	return len(__ractx.v10) != 0
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep32() {
	__ractx.v0.Fatalf("still wrote %d records after the clock failure", len(__ractx.v10))
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deThen31() {
	__ractx._ra6ff7c9deStep32()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIf29() {
	if __ractx._ra6ff7c9deCond30() {
		__ractx._ra6ff7c9deThen31()
	}
}
