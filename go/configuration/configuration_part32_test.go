package configuration_test

import (
	"os"
	"path/filepath"
	"reassay/configuration"
	"testing"
)

type _ra890d4149Ctx struct {
	v0     *testing.T
	v1     string
	v2     *configuration.Store
	v3     configuration.Configuration
	v4     configuration.Revision
	v5     error
	v6     error
	v7     error
	v8     []configuration.Configuration
	v9     configuration.Configuration
	v10    configuration.Revision
	defers []func()
}

func (__ractx *_ra890d4149Ctx) _ra890d4149Step1() {
	__ractx.v1 = filepath.Join(__ractx.v0.TempDir(), "configurations.json")
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step2() {
	__ractx.v2 = openStore(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step3() {
	__ractx.v3, __ractx.v4, __ractx.v5 = __ractx.v2.Create("Draft", fullRevision())
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Cond5() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step7() {
	__ractx.v0.Fatalf("Create: %v", __ractx.v5)
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Then6() {
	__ractx._ra890d4149Step7()
}
func (__ractx *_ra890d4149Ctx) _ra890d4149If4() {
	if __ractx._ra890d4149Cond5() {
		__ractx._ra890d4149Then6()
	}
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra890d4149Ctx) _ra890d4149IfInit10() {
	__ractx.v6 = os.WriteFile(__ractx.v1, []byte(`{"configurations":[`), 0o600)
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step12() {
	__ractx.v0.Fatalf("WriteFile: %v", __ractx.v6)
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Then11() {
	__ractx._ra890d4149Step12()
}
func (__ractx *_ra890d4149Ctx) _ra890d4149If8() {
	__ractx._ra890d4149IfInit10()
	if __ractx._ra890d4149Cond9() {
		__ractx._ra890d4149Then11()
	}
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Cond14() bool {
	return __ractx.v7 == nil
}
func (__ractx *_ra890d4149Ctx) _ra890d4149IfInit15() {
	__ractx.v7 = __ractx.v2.Reload()
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step17() {
	__ractx.v0.Fatal("Reload accepted a corrupt file")
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Then16() {
	__ractx._ra890d4149Step17()
}
func (__ractx *_ra890d4149Ctx) _ra890d4149If13() {
	__ractx._ra890d4149IfInit15()
	if __ractx._ra890d4149Cond14() {
		__ractx._ra890d4149Then16()
	}
}
func (__ractx *_ra890d4149Ctx) _ra890d4149Step18() {
	__ractx.v8, __ractx.v5 = __ractx.v2.List()
}
