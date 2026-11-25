package modelserver

import (
	"errors"
	"reassay/store"
)

type storeErrorMatcher struct {
	kind  error
	match func(error) bool
}

var storeErrorMatchers = []storeErrorMatcher{{kind: errConflict, match: func(err error) bool {
	return errors.Is(err, store.ErrKilled)
}}, {kind: errNotFound, match: isMissingSession}, {kind: errConflict, match: isUniqueStoreError}}

func storeError(err error) (result1 error) {
	__ractx := &_ra2b44cc25Ctx{v0: err}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra2b44cc25RecoverReturn(value)
	}()
	defer func() {
		_ra2b44cc25RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra2b44cc25Ctx struct {
	v0     error
	t1     error
	v2     error
	v3     storeErrorMatcher
	defers []func()
	t5     []storeErrorMatcher
}

func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25Cond2() bool {
	return __ractx.v0 == nil
}
func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25Then3() {
	{
		__ractx.t1 = nil
		panic(_ra2b44cc25Return)
	}
}
func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25If1() {
	if __ractx._ra2b44cc25Cond2() {
		__ractx._ra2b44cc25Then3()
	}
}
func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25Step4() {
	__ractx.v2 = errInternal
}
func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25RangeValue6() {
	__ractx.t5 = storeErrorMatchers
}
func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25Cond9() bool {
	return __ractx.v3.match(__ractx.v0)
}
func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25Step11() {
	__ractx.v2 = __ractx.v3.kind
}
func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25Then10() {
	__ractx._ra2b44cc25Step11()
	panic(_ra2b44cc25Loop{id: 1, breakLoop: true})
}
func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25If8() {
	if __ractx._ra2b44cc25Cond9() {
		__ractx._ra2b44cc25Then10()
	}
}
func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25Loop7() {
	__ractx._ra2b44cc25If8()
}
func (__ractx *_ra2b44cc25Ctx) _ra2b44cc25Range5() {
	__ractx._ra2b44cc25RangeValue6()
	for _, __ractx.v3 = range __ractx.t5 {
		if _ra2b44cc25RunLoop(1, func() {
			__ractx._ra2b44cc25Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra2b44cc25Ctx) execute() {
	__ractx._ra2b44cc25If1()
	__ractx._ra2b44cc25Step4()
	__ractx._ra2b44cc25Range5()
	{
		__ractx.t1 = &serviceError{kind: __ractx.v2, message: __ractx.v0.Error(), cause: __ractx.v0}
		panic(_ra2b44cc25Return)
	}
}

var _ra2b44cc25Return = &struct{}{}
