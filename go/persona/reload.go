package persona

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

func (c *Catalog) Reload() (result1 error) {
	__ractx := &_ra9d238b95Ctx{v0: c}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra9d238b95RecoverReturn(value)
	}()
	defer func() {
		_ra9d238b95RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9d238b95Ctx struct {
	v0     *Catalog
	t1     error
	v2     []byte
	v3     error
	v4     *Catalog
	v5     storedCatalog
	v6     error
	v7     error
	defers []func()
}

func (__ractx *_ra9d238b95Ctx) _ra9d238b95Step1() {
	__ractx.v0.mu.Lock()
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Step2() {
	__ractx.v2, __ractx.v3 = os.ReadFile(__ractx.v0.path)
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Cond4() bool {
	return __ractx.v3 != nil && !errors.Is(__ractx.v3, os.ErrNotExist)
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Then5() {
	{
		__ractx.t1 = fmt.Errorf("persona: failed to read catalog file: %w", __ractx.v3)
		panic(_ra9d238b95Return)
	}
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95If3() {
	if __ractx._ra9d238b95Cond4() {
		__ractx._ra9d238b95Then5()
	}
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Step6() {
	__ractx.v4 = &Catalog{path: __ractx.v0.path, skills: make(map[string][]Skill), personas: make(map[string][]Persona)}
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Cond8() bool {
	return errors.Is(__ractx.v3, os.ErrNotExist) || len(bytes.TrimSpace(__ractx.v2)) == 0
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Step10() {
	__ractx.v0.skills = __ractx.v4.skills
	__ractx.v0.personas = __ractx.v4.personas
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Then9() {
	__ractx._ra9d238b95Step10()
	{
		__ractx.t1 = nil
		panic(_ra9d238b95Return)
	}
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95If7() {
	if __ractx._ra9d238b95Cond8() {
		__ractx._ra9d238b95Then9()
	}
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Cond12() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95IfInit13() {
	__ractx.v6 = json.Unmarshal(__ractx.v2, &__ractx.v5)
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Then14() {
	{
		__ractx.t1 = fmt.Errorf("persona: catalog file is not valid JSON: %w", __ractx.v6)
		panic(_ra9d238b95Return)
	}
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95If11() {
	__ractx._ra9d238b95IfInit13()
	if __ractx._ra9d238b95Cond12() {
		__ractx._ra9d238b95Then14()
	}
}
