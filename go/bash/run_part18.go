package bash

import (
	"reassay/world"
	"strings"
)

func _rae5f687b3LoopMatches(signal _rae5f687b3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae5f687b3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae5f687b3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func applyPair(w *world.World, op world.Op) (world.Pair, error) {
	inverse, err := op.Inverse(w)
	if err != nil {
		return world.Pair{}, err
	}
	if err := op.Apply(w); err != nil {
		return world.Pair{}, err
	}
	return world.Pair{Forward: op, Inverse: inverse}, nil
}
func mkdirPairs(w *world.World, path string) (result1 []world.Pair, result2 error) {
	__ractx := &_ra5da43a99Ctx{v0: w, v1: path}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra5da43a99RecoverReturn(value)
	}()
	defer func() {
		_ra5da43a99RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5da43a99Ctx struct {
	v0     *world.World
	v1     string
	t2     []world.Pair
	t3     error
	v4     []world.Pair
	v5     string
	v6     string
	v7     bool
	v8     error
	v9     world.Pair
	defers []func()
	t11    []string
}

func (__ractx *_ra5da43a99Ctx) _ra5da43a99Step1() {
	__ractx.v5 = ""
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99RangeValue3() {
	__ractx.t11 = strings.Split(__ractx.v1, "/")
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Cond6() bool {
	return __ractx.v6 == ""
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Then7() {
	panic(_ra5da43a99Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99If5() {
	if __ractx._ra5da43a99Cond6() {
		__ractx._ra5da43a99Then7()
	}
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Cond9() bool {
	return __ractx.v5 == ""
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Step11() {
	__ractx.v5 = __ractx.v6
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99Then10() {
	__ractx._ra5da43a99Step11()
}
func (__ractx *_ra5da43a99Ctx) _ra5da43a99If8() {
	if __ractx._ra5da43a99Cond9() {
		__ractx._ra5da43a99Then10()
		return
	} else {
		__ractx._ra5da43a99Else12()
	}
}
