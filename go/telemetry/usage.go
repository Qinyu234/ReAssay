package telemetry

func langfuseUsageDetails(attrs map[string]string) (result1 string) {
	__ractx := &_rab6c1ee15Ctx{v0: attrs}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rab6c1ee15RecoverReturn(value)
	}()
	defer func() {
		_rab6c1ee15RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab6c1ee15Ctx struct {
	v0     map[string]string
	t1     string
	v2     map[string]int
	v3     int
	v4     bool
	v5     int
	v6     bool
	v7     int
	v8     bool
	v9     int
	v10    bool
	v11    int
	v12    bool
	v13    []byte
	v14    error
	defers []func()
}

func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Step1() {
	__ractx.v2 = make(map[string]int)
	__ractx.v3, __ractx.v4 = attributeInt(__ractx.v0["gen_ai.usage.input_tokens"])
	__ractx.v5, __ractx.v6 = attributeInt(__ractx.v0["gen_ai.usage.output_tokens"])
	__ractx.v7, __ractx.v8 = attributeInt(__ractx.v0["gen_ai.usage.cache_read.input_tokens"])
	__ractx.v9, __ractx.v10 = attributeInt(__ractx.v0["gen_ai.usage.cache_creation.input_tokens"])
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Cond3() bool {
	return __ractx.v4
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Step5() {
	__ractx.v2["input"] = __ractx.v3
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Then4() {
	__ractx._rab6c1ee15Step5()
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15If2() {
	if __ractx._rab6c1ee15Cond3() {
		__ractx._rab6c1ee15Then4()
	}
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Cond7() bool {
	return __ractx.v6
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Step9() {
	__ractx.v2["output"] = __ractx.v5
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Then8() {
	__ractx._rab6c1ee15Step9()
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15If6() {
	if __ractx._rab6c1ee15Cond7() {
		__ractx._rab6c1ee15Then8()
	}
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Cond11() bool {
	return __ractx.v12
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15IfInit12() {
	__ractx.v11, __ractx.v12 = attributeInt(__ractx.v0["gen_ai.usage.total_tokens"])
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Step14() {
	__ractx.v2["total"] = __ractx.v11
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Then13() {
	__ractx._rab6c1ee15Step14()
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15If10() {
	__ractx._rab6c1ee15IfInit12()
	if __ractx._rab6c1ee15Cond11() {
		__ractx._rab6c1ee15Then13()
		return
	} else {
		__ractx._rab6c1ee15Else15()
	}
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Cond17() bool {
	return __ractx.v4 && __ractx.v6
}
func (__ractx *_rab6c1ee15Ctx) _rab6c1ee15Step19() {
	__ractx.v2["total"] = __ractx.v3 + __ractx.v5
}
