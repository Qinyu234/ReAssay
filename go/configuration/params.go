package configuration

import "math"

func validateBudgetParams(budget Budget, params Params) (result1 error) {
	__ractx := &_raccb27c7fCtx{v0: budget, v1: params}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_raccb27c7fRecoverReturn(value)
	}()
	defer func() {
		_raccb27c7fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raccb27c7fCtx struct {
	v0     Budget
	v1     Params
	t2     error
	defers []func()
	t4     string
}

func (__ractx *_raccb27c7fCtx) _raccb27c7fCond2() bool {
	return __ractx.v0.ContextTokens < 0
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fThen3() {
	{
		__ractx.t2 = &ValidationError{Field: "budget.contextTokens", Reason: "must not be negative"}
		panic(_raccb27c7fReturn)
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fIf1() {
	if __ractx._raccb27c7fCond2() {
		__ractx._raccb27c7fThen3()
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fCond5() bool {
	return __ractx.v0.MaxSteps < 0 || __ractx.v0.MaxSteps > 10000
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fThen6() {
	{
		__ractx.t2 = &ValidationError{Field: "budget.maxSteps", Reason: "must be between 0 and 10000"}
		panic(_raccb27c7fReturn)
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fIf4() {
	if __ractx._raccb27c7fCond5() {
		__ractx._raccb27c7fThen6()
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fCond8() bool {
	return __ractx.v0.Concurrency < 0 || __ractx.v0.Concurrency > 10000
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fThen9() {
	{
		__ractx.t2 = &ValidationError{Field: "budget.concurrency", Reason: "must be between 0 and 10000"}
		panic(_raccb27c7fReturn)
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fIf7() {
	if __ractx._raccb27c7fCond8() {
		__ractx._raccb27c7fThen9()
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fCond11() bool {
	return _raAny(func() bool {
		return math.IsNaN(__ractx.v1.Temperature)
	}, func() bool {
		return math.IsInf(__ractx.v1.Temperature,
			0)
	}, func() bool {
		return __ractx.v1.Temperature < 0
	}, func() bool {
		return __ractx.v1.Temperature > 2
	})
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fThen12() {
	{
		__ractx.t2 = &ValidationError{Field: "params.temperature", Reason: "must be between 0 and 2"}
		panic(_raccb27c7fReturn)
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fIf10() {
	if __ractx._raccb27c7fCond11() {
		__ractx._raccb27c7fThen12()
	}
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fCond14() bool {
	return __ractx.v1.MaxOutput < 0
}
func (__ractx *_raccb27c7fCtx) _raccb27c7fThen15() {
	{
		__ractx.t2 = &ValidationError{Field: "params.maxOutput", Reason: "must not be negative"}
		panic(_raccb27c7fReturn)
	}
}
