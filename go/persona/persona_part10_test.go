package persona

import "testing"

func _ra4e2730ecAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4e2730ecAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestResolveOrderDedupeAndDigest(t *testing.T) {
	__ractx := &_ra983c2bb6Ctx{v0: t}
	defer func() {
		value := recover()
		_ra983c2bb6RecoverReturn(value)
	}()
	defer func() {
		_ra983c2bb6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra983c2bb6Ctx struct {
	v0     *testing.T
	v1     *Catalog
	v2     Skill
	v3     error
	v4     Skill
	v5     error
	v6     Persona
	v7     error
	v8     Resolved
	v9     error
	v10    []string
	v11    int
	v12    string
	v13    error
	v14    Resolved
	v15    Persona
	v16    error
	v17    Resolved
	defers []func()
	t19    []string
}

func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step1() {
	__ractx.v1, _ = openCatalog(__ractx.v0)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step2() {
	__ractx.v2 = testSkill("alpha")
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step3() {
	__ractx.v2.Tools = []string{"read", "bash"}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step4() {
	__ractx.v2.Instructions = "alpha instructions"
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond6() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6IfInit7() {
	_, __ractx.v3 = __ractx.v1.PublishSkill(__ractx.v2, 0)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step9() {
	__ractx.v0.Fatalf("create alpha: %v", __ractx.v3)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then8() {
	__ractx._ra983c2bb6Step9()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If5() {
	__ractx._ra983c2bb6IfInit7()
	if __ractx._ra983c2bb6Cond6() {
		__ractx._ra983c2bb6Then8()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step10() {
	__ractx.v4 = testSkill("beta")
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step11() {
	__ractx.v4.Tools = []string{"bash", "todo"}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step12() {
	__ractx.v4.Instructions = "beta instructions"
}
