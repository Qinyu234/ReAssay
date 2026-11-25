package configuration

func validateRevision(content *Revision) (result1 error) {
	__ractx := &_rac9f64d01Ctx{v0: content}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rac9f64d01RecoverReturn(value)
	}()
	defer func() {
		_rac9f64d01RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac9f64d01Ctx struct {
	v0     *Revision
	t1     error
	v2     error
	v3     error
	v4     error
	v5     int
	v6     string
	v7     string
	v8     error
	defers []func()
	t10    []string
}

func (__ractx *_rac9f64d01Ctx) _rac9f64d01Cond2() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01IfInit3() {
	__ractx.v2 = validateOptionalText("provider", __ractx.v0.Provider)
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Then4() {
	{
		__ractx.t1 = __ractx.v2
		panic(_rac9f64d01Return)
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01If1() {
	__ractx._rac9f64d01IfInit3()
	if __ractx._rac9f64d01Cond2() {
		__ractx._rac9f64d01Then4()
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Cond6() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01IfInit7() {
	__ractx.v3 = validateOptionalText("model", __ractx.v0.Model)
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Then8() {
	{
		__ractx.t1 = __ractx.v3
		panic(_rac9f64d01Return)
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01If5() {
	__ractx._rac9f64d01IfInit7()
	if __ractx._rac9f64d01Cond6() {
		__ractx._rac9f64d01Then8()
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Cond10() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01IfInit11() {
	__ractx.v4 = validateOptionalText("persona", __ractx.v0.Persona)
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Then12() {
	{
		__ractx.t1 = __ractx.v4
		panic(_rac9f64d01Return)
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01If9() {
	__ractx._rac9f64d01IfInit11()
	if __ractx._rac9f64d01Cond10() {
		__ractx._rac9f64d01Then12()
	}
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Cond14() bool {
	return len(__ractx.v0.Instructions) > 100
}
func (__ractx *_rac9f64d01Ctx) _rac9f64d01Then15() {
	{
		__ractx.t1 = &ValidationError{Field: "instructions", Reason: "must contain at most 100 entries"}
		panic(_rac9f64d01Return)
	}
}
