package bash

import (
	"errors"
	"strings"
)

func _ra23763f82All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra23763f82Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseTwoPaths(verb string, args []string) (*step, error) {
	src, dst, err := twoArgs(args, verb+" needs src dst")
	if err != nil {
		return nil, err
	}
	kind := stepCp
	if verb == "mv" {
		kind = stepMv
	}
	return &step{kind: kind, src: src, dst: dst}, nil
}
func parseSedStep(args []string) (result1 *step, result2 error) {
	__ractx := &_raa7c5eaeeCtx{v0: args}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raa7c5eaeeRecoverReturn(value)
	}()
	defer func() {
		_raa7c5eaeeRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raa7c5eaeeCtx struct {
	v0     []string
	t1     *step
	t2     error
	v3     string
	v4     []string
	v5     []string
	v6     string
	v7     string
	v8     []string
	v9     []string
	v10    func()
	v11    int
	v12    string
	defers []func()
}

func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeCond2() bool {
	return len(__ractx.v0) == 0 || !strings.HasPrefix(__ractx.v0[0], "-i")
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeThen3() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("sed needs -i")
		panic(_raa7c5eaeeReturn)
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeIf1() {
	if __ractx._raa7c5eaeeCond2() {
		__ractx._raa7c5eaeeThen3()
	}
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep4() {
	__ractx.v3 = __ractx.v0[0]
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep5() {
	__ractx.v4 = __ractx.v0[1:]
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeCond7() bool {
	return __ractx.v6 != ""
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeIfInit8() {
	__ractx.v6 = strings.TrimSpace(__ractx.v3[2:])
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeStep10() {
	__ractx.v5 = append(__ractx.v5, splitScripts(__ractx.v6)...)
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeThen9() {
	__ractx._raa7c5eaeeStep10()
}
func (__ractx *_raa7c5eaeeCtx) _raa7c5eaeeIf6() {
	__ractx._raa7c5eaeeIfInit8()
	if __ractx._raa7c5eaeeCond7() {
		__ractx._raa7c5eaeeThen9()
	}
}
