package persona

import (
	"fmt"
	"sort"
)

func (c *Catalog) ListSkills() []Skill {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Skill, 0, len(c.skills))
	for _, revisions := range c.skills {
		out = append(out, cloneSkill(revisions[len(revisions)-1]))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].ID < out[j].ID
	})
	return out
}
func (c *Catalog) Skill(id string, revision int64) (Skill, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.skillLocked(id, revision)
}
func (c *Catalog) skillLocked(id string, revision int64) (result1 Skill, result2 error) {
	__ractx := &_ra69eb2e7dCtx{v0: c, v1: id, v2: revision}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra69eb2e7dRecoverReturn(value)
	}()
	defer func() {
		_ra69eb2e7dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra69eb2e7dCtx struct {
	v0     *Catalog
	v1     string
	v2     int64
	t3     Skill
	t4     error
	v5     []Skill
	v6     bool
	defers []func()
}

func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dCond2() bool {
	return !validID(__ractx.v1)
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dThen3() {
	{
		__ractx.t3, __ractx.t4 = Skill{}, fmt.Errorf("%w: skill id %q", ErrInvalid, __ractx.v1)
		panic(_ra69eb2e7dReturn)
	}
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dIf1() {
	if __ractx._ra69eb2e7dCond2() {
		__ractx._ra69eb2e7dThen3()
	}
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dCond5() bool {
	return __ractx.v2 < 0
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dThen6() {
	{
		__ractx.t3, __ractx.t4 = Skill{}, fmt.Errorf("%w: revision must not be negative", ErrInvalid)
		panic(_ra69eb2e7dReturn)
	}
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dIf4() {
	if __ractx._ra69eb2e7dCond5() {
		__ractx._ra69eb2e7dThen6()
	}
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dStep7() {
	__ractx.v5, __ractx.v6 = __ractx.v0.skills[__ractx.v1]
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dCond9() bool {
	return !__ractx.v6
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dThen10() {
	{
		__ractx.t3, __ractx.t4 = Skill{}, fmt.Errorf("%w: skill %q", ErrNotFound, __ractx.v1)
		panic(_ra69eb2e7dReturn)
	}
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dIf8() {
	if __ractx._ra69eb2e7dCond9() {
		__ractx._ra69eb2e7dThen10()
	}
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dCond12() bool {
	return __ractx.v2 == 0
}
func (__ractx *_ra69eb2e7dCtx) _ra69eb2e7dStep14() {
	__ractx.v2 = int64(len(__ractx.v5))
}
