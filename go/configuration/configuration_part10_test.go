package configuration_test

import (
	"path/filepath"
	"reassay/configuration"
	"testing"
)

func _ra6c3ca0cdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPublishKeepsImmutableRevisions(t *testing.T) {
	__ractx := &_ra140a670Ctx{v0: t}
	defer func() {
		value := recover()
		_ra140a670RecoverReturn(value)
	}()
	defer func() {
		_ra140a670RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra140a670Ctx struct {
	v0     *testing.T
	v1     *configuration.Store
	v2     configuration.Configuration
	v3     configuration.Revision
	v4     error
	v5     configuration.Revision
	v6     configuration.Configuration
	v7     configuration.Revision
	v8     configuration.Revision
	v9     configuration.Revision
	v10    []configuration.RevisionMeta
	v11    error
	v12    error
	v13    configuration.Configuration
	v14    configuration.Revision
	v15    error
	defers []func()
}

func (__ractx *_ra140a670Ctx) _ra140a670Step1() {
	__ractx.v1 = openStore(__ractx.v0, filepath.Join(__ractx.v0.TempDir(), "configurations.json"))
}
func (__ractx *_ra140a670Ctx) _ra140a670Step2() {
	__ractx.v2, __ractx.v3, __ractx.v4 = __ractx.v1.Create("Draft", fullRevision())
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond4() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra140a670Ctx) _ra140a670Step6() {
	__ractx.v0.Fatalf("Create: %v", __ractx.v4)
}
func (__ractx *_ra140a670Ctx) _ra140a670Then5() {
	__ractx._ra140a670Step6()
}
func (__ractx *_ra140a670Ctx) _ra140a670If3() {
	if __ractx._ra140a670Cond4() {
		__ractx._ra140a670Then5()
	}
}
func (__ractx *_ra140a670Ctx) _ra140a670Step7() {
	__ractx.v5 = fullRevision()
}
func (__ractx *_ra140a670Ctx) _ra140a670Step8() {
	__ractx.v5.Model = "gpt-y"
}
func (__ractx *_ra140a670Ctx) _ra140a670Step9() {
	__ractx.v5.Instructions = []string{"instruction_c"}
}
func (__ractx *_ra140a670Ctx) _ra140a670Step10() {
	__ractx.v5.Params.Temperature = 1.1
}
func (__ractx *_ra140a670Ctx) _ra140a670Step11() {
	__ractx.v6, __ractx.v7, __ractx.v4 = __ractx.v1.Publish(__ractx.v2.ID, 1, "Published", __ractx.v5)
}
func (__ractx *_ra140a670Ctx) _ra140a670Cond13() bool {
	return __ractx.v4 != nil
}
