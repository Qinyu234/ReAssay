package persona

import (
	"encoding/json"
	"fmt"
	"sort"
)

func (c *Catalog) saveLocked() (result1 error) {
	__ractx := &_ra55f583f8Ctx{v0: c}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra55f583f8RecoverReturn(value)
	}()
	defer func() {
		_ra55f583f8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra55f583f8Ctx struct {
	v0     *Catalog
	t1     error
	v2     storedCatalog
	v3     string
	v4     []Skill
	v5     string
	v6     []Persona
	v7     []byte
	v8     error
	defers []func()
	t10    map[string][]Skill
	t11    map[string][]Persona
}

func (__ractx *_ra55f583f8Ctx) _ra55f583f8Step1() {
	__ractx.v2 = storedCatalog{Version: storageVersion}
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8RangeValue3() {
	__ractx.t10 = __ractx.v0.skills
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8Step5() {
	__ractx.v2.Skills = append(__ractx.v2.Skills, skillRecord{ID: __ractx.v3, Revisions: cloneSkills(__ractx.v4)})
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8Loop4() {
	__ractx._ra55f583f8Step5()
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8Range2() {
	__ractx._ra55f583f8RangeValue3()
	for __ractx.v3, __ractx.v4 = range __ractx.t10 {
		if _ra55f583f8RunLoop(1, func() {
			__ractx._ra55f583f8Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8RangeValue7() {
	__ractx.t11 = __ractx.v0.personas
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8Step9() {
	__ractx.v2.Personas = append(__ractx.v2.Personas, personaRecord{ID: __ractx.v5, Revisions: clonePersonas(__ractx.v6)})
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8Loop8() {
	__ractx._ra55f583f8Step9()
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8Range6() {
	__ractx._ra55f583f8RangeValue7()
	for __ractx.v5, __ractx.v6 = range __ractx.t11 {
		if _ra55f583f8RunLoop(2, func() {
			__ractx._ra55f583f8Loop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8Step10() {
	sort.Slice(__ractx.v2.Skills, func(i, j int) bool {
		return __ractx.v2.Skills[i].ID < __ractx.v2.Skills[j].ID
	})
	sort.Slice(__ractx.v2.Personas, func(i, j int) bool {
		return __ractx.v2.Personas[i].ID < __ractx.v2.Personas[j].ID
	})
	__ractx.v7, __ractx.v8 = json.MarshalIndent(__ractx.v2, "", "  ")
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8Cond12() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8Then13() {
	{
		__ractx.t1 = fmt.Errorf("persona: failed to serialize catalog: %w", __ractx.v8)
		panic(_ra55f583f8Return)
	}
}
func (__ractx *_ra55f583f8Ctx) _ra55f583f8If11() {
	if __ractx._ra55f583f8Cond12() {
		__ractx._ra55f583f8Then13()
	}
}
