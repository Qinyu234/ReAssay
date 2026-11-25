package configuration_test

import (
	"errors"
	"reassay/configuration"
)

func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep12() {
	__ractx.v0.Fatalf("Open second: %v", __ractx.v4)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bThen11() {
	__ractx._ra7917ec1bStep12()
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIf9() {
	if __ractx._ra7917ec1bCond10() {
		__ractx._ra7917ec1bThen11()
	}
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep13() {
	__ractx.v0.Cleanup(func() {
		if err := __ractx.v5.Close(); err != nil {
			__ractx.v0.Errorf("Close second: %v", err)
		}
	})
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep14() {
	__ractx.v6 = fullRevision()
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep15() {
	__ractx.v6.Model = "gpt-z"
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep16() {
	__ractx.v6.Instructions = []string{"instruction_remote"}
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bCond18() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIfInit19() {
	_, _, __ractx.v7 = __ractx.v5.Publish(__ractx.v3.ID, 1, "Published elsewhere", __ractx.v6)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep21() {
	__ractx.v0.Fatalf("Publish: %v", __ractx.v7)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bThen20() {
	__ractx._ra7917ec1bStep21()
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIf17() {
	__ractx._ra7917ec1bIfInit19()
	if __ractx._ra7917ec1bCond18() {
		__ractx._ra7917ec1bThen20()
	}
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bCond23() bool {
	return !errors.Is(__ractx.v8, configuration.ErrNotFound)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIfInit24() {
	_, __ractx.v8 = __ractx.v2.Revision(__ractx.v3.ID, 2)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep26() {
	__ractx.v0.Fatalf("revision 2 before Reload error = %v, want ErrNotFound", __ractx.v8)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bThen25() {
	__ractx._ra7917ec1bStep26()
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIf22() {
	__ractx._ra7917ec1bIfInit24()
	if __ractx._ra7917ec1bCond23() {
		__ractx._ra7917ec1bThen25()
	}
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bCond28() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bIfInit29() {
	__ractx.v9 = __ractx.v2.Reload()
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bStep31() {
	__ractx.v0.Fatalf("Reload: %v", __ractx.v9)
}
func (__ractx *_ra7917ec1bCtx) _ra7917ec1bThen30() {
	__ractx._ra7917ec1bStep31()
}
