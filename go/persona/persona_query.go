package persona

import (
	"fmt"
	"sort"
)

func (c *Catalog) ListPersonas() []Persona {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Persona, 0, len(c.personas))
	for _, revisions := range c.personas {
		out = append(out, clonePersona(revisions[len(revisions)-1]))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out
}
func (c *Catalog) Persona(id string, revision int64) (Persona, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.personaLocked(id, revision)
}
func (c *Catalog) personaLocked(id string, revision int64) (result1 Persona, result2 error) {
	__ractx := &_ra6c951489Ctx{v0: c, v1: id, v2: revision}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra6c951489RecoverReturn(value)
	}()
	defer func() {
		_ra6c951489RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6c951489Ctx struct {
	v0     *Catalog
	v1     string
	v2     int64
	t3     Persona
	t4     error
	v5     []Persona
	v6     bool
	defers []func()
}

func (__ractx *_ra6c951489Ctx) _ra6c951489Cond2() bool {
	return !validID(__ractx.v1)
}
func (__ractx *_ra6c951489Ctx) _ra6c951489Then3() {
	{
		__ractx.t3, __ractx.t4 = Persona{}, fmt.Errorf("%w: persona id %q", ErrInvalid, __ractx.v1)
		panic(_ra6c951489Return)
	}
}
func (__ractx *_ra6c951489Ctx) _ra6c951489If1() {
	if __ractx._ra6c951489Cond2() {
		__ractx._ra6c951489Then3()
	}
}
func (__ractx *_ra6c951489Ctx) _ra6c951489Cond5() bool {
	return __ractx.v2 < 0
}
func (__ractx *_ra6c951489Ctx) _ra6c951489Then6() {
	{
		__ractx.t3, __ractx.t4 = Persona{}, fmt.Errorf("%w: revision must not be negative", ErrInvalid)
		panic(_ra6c951489Return)
	}
}
func (__ractx *_ra6c951489Ctx) _ra6c951489If4() {
	if __ractx._ra6c951489Cond5() {
		__ractx._ra6c951489Then6()
	}
}
func (__ractx *_ra6c951489Ctx) _ra6c951489Step7() {
	__ractx.v5, __ractx.v6 = __ractx.v0.personas[__ractx.v1]
}
func (__ractx *_ra6c951489Ctx) _ra6c951489Cond9() bool {
	return !__ractx.v6
}
func (__ractx *_ra6c951489Ctx) _ra6c951489Then10() {
	{
		__ractx.t3, __ractx.t4 = Persona{}, fmt.Errorf("%w: persona %q", ErrNotFound, __ractx.v1)
		panic(_ra6c951489Return)
	}
}
func (__ractx *_ra6c951489Ctx) _ra6c951489If8() {
	if __ractx._ra6c951489Cond9() {
		__ractx._ra6c951489Then10()
	}
}
func (__ractx *_ra6c951489Ctx) _ra6c951489Cond12() bool {
	return __ractx.v2 == 0
}
func (__ractx *_ra6c951489Ctx) _ra6c951489Step14() {
	__ractx.v2 = int64(len(__ractx.v5))
}
