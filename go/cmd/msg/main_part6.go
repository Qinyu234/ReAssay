package main

import (
	"reassay/store"
	"reassay/world"
)

func _ra3c49b9b6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3c49b9b6Return {
		panic(value)
	}
}
func _ra3c49b9b6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3c49b9b6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3c49b9b6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3c49b9b6Loop)
	if !_ra3c49b9b6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3c49b9b6LoopMatches(signal _ra3c49b9b6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3c49b9b6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3c49b9b6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func environmentNotice(opts msgOptions, session *store.Session, chain *world.Chain, text *string) (result1 string) {
	__ractx := &_ra141cbdebCtx{v0: opts, v1: session, v2: chain, v3: text}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra141cbdebRecoverReturn(value)
	}()
	defer func() {
		_ra141cbdebRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra141cbdebCtx struct {
	v0     msgOptions
	v1     *store.Session
	v2     *world.Chain
	v3     *string
	t4     string
	v5     world.Record
	v6     bool
	v7     error
	v8     world.Interrupt
	v9     bool
	v10    string
	v11    error
	defers []func()
}

func (__ractx *_ra141cbdebCtx) _ra141cbdebCond2() bool {
	return !__ractx.v0.tools
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebThen3() {
	{
		__ractx.t4 = ""
		panic(_ra141cbdebReturn)
	}
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebIf1() {
	if __ractx._ra141cbdebCond2() {
		__ractx._ra141cbdebThen3()
	}
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebStep4() {
	__ractx.v5, __ractx.v6, __ractx.v7 = __ractx.v2.Tail()
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebCond6() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra141cbdebCtx) _ra141cbdebStep8() {
	fail("cannot read chain tail: " + __ractx.v7.Error())
}
