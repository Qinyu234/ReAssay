package persona

import (
	"errors"
	"sync"
	"testing"
)

func _ra83c7bf8aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestConcurrentPublishKeepsOneWinner(t *testing.T) {
	catalog, _ := openCatalog(t)
	if _, err := catalog.PublishSkill(testSkill("race"), 0); err != nil {
		t.Fatalf("create skill: %v", err)
	}
	const workers = 24
	var wg sync.WaitGroup
	results := make(chan error, workers)
	for index := 0; index < workers; index++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			value := testSkill("race")
			value.Description = "concurrent version"
			_, err := catalog.PublishSkill(value, 1)
			results <- err
		}(index)
	}
	wg.Wait()
	close(results)
	winners := 0
	conflicts := 0
	for err := range results {
		switch {
		case err == nil:
			winners++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if winners != 1 || conflicts != workers-1 {
		t.Fatalf("%d successes, %d conflicts", winners, conflicts)
	}
	latest, err := catalog.Skill("race", 0)
	if err != nil || latest.Revision != 2 {
		t.Fatalf("latest revision = %+v, %v", latest, err)
	}
	if _, err := catalog.Skill("race", 3); !errors.Is(err, ErrNotFound) {
		t.Fatalf("revision 3 should not exist: %v", err)
	}
}
func TestPersistenceAcrossOpen(t *testing.T) {
	__ractx := &_ra98387108Ctx{v0: t}
	defer func() {
		value := recover()
		_ra98387108RecoverReturn(value)
	}()
	defer func() {
		_ra98387108RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra98387108Ctx struct {
	v0     *testing.T
	v1     *Catalog
	v2     string
	v3     Skill
	v4     error
	v5     *Catalog
	v6     error
	v7     Skill
	defers []func()
}

func (__ractx *_ra98387108Ctx) _ra98387108Step1() {
	__ractx.v1, __ractx.v2 = openCatalog(__ractx.v0)
}
func (__ractx *_ra98387108Ctx) _ra98387108Step2() {
	__ractx.v3 = testSkill("persisted")
}
func (__ractx *_ra98387108Ctx) _ra98387108Step3() {
	__ractx.v3.Tools = []string{"read", "edit"}
}
func (__ractx *_ra98387108Ctx) _ra98387108Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra98387108Ctx) _ra98387108IfInit6() {
	_, __ractx.v4 = __ractx.v1.PublishSkill(__ractx.v3, 0)
}
func (__ractx *_ra98387108Ctx) _ra98387108Step8() {
	__ractx.v0.Fatalf("create: %v", __ractx.v4)
}
func (__ractx *_ra98387108Ctx) _ra98387108Then7() {
	__ractx._ra98387108Step8()
}
