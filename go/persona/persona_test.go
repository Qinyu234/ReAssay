package persona

import (
	"os"
	"path/filepath"
	"testing"
)

func testSkill(id string) Skill {
	return Skill{ID: id, Name: "skill " + id, Description: "test skill",
		Instructions: "read before editing.", Tools: []string{"read"}}
}
func openCatalog(t *testing.T) (*Catalog, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "personas.json")
	catalog, err := Open(path)
	if err != nil {
		t.Fatalf("open catalog: %v", err)
	}
	return catalog, path
}
func TestSeedDefaults(t *testing.T) {
	__ractx := &_ra8443b876Ctx{v0: t}
	defer func() {
		value := recover()
		_ra8443b876RecoverReturn(value)
	}()
	defer func() {
		_ra8443b876RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8443b876Ctx struct {
	v0     *testing.T
	v1     *Catalog
	v2     string
	v3     []Skill
	v4     []string
	v5     int
	v6     string
	v7     []Persona
	v8     map[string]Persona
	v9     Persona
	v10    os.FileInfo
	v11    error
	v12    *Catalog
	defers []func()
	t14    []string
	t15    []Persona
}

func (__ractx *_ra8443b876Ctx) _ra8443b876Step1() {
	__ractx.v1, __ractx.v2 = openCatalog(__ractx.v0)
	__ractx.v3 = __ractx.v1.ListSkills()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step2() {
	__ractx.v4 = []string{"change", "delegate", "explore", "plan", "run"}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Cond4() bool {
	return len(__ractx.v3) != len(__ractx.v4)
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step6() {
	__ractx.v0.Fatalf("default skill count = %d, want %d", len(__ractx.v3), len(__ractx.v4))
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Then5() {
	__ractx._ra8443b876Step6()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876If3() {
	if __ractx._ra8443b876Cond4() {
		__ractx._ra8443b876Then5()
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876RangeValue8() {
	__ractx.t14 = __ractx.v4
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Cond11() bool {
	return __ractx.v3[__ractx.v5].ID != __ractx.v6
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step13() {
	__ractx.v0.Fatalf("skill %d = %q, want %q", __ractx.v5, __ractx.v3[__ractx.v5].ID, __ractx.v6)
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Then12() {
	__ractx._ra8443b876Step13()
}
func (__ractx *_ra8443b876Ctx) _ra8443b876If10() {
	if __ractx._ra8443b876Cond11() {
		__ractx._ra8443b876Then12()
	}
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Cond15() bool {
	return __ractx.v3[__ractx.v5].Revision != 1
}
func (__ractx *_ra8443b876Ctx) _ra8443b876Step17() {
	__ractx.v0.Fatalf("skill %q revision = %d", __ractx.v6, __ractx.v3[__ractx.v5].Revision)
}
