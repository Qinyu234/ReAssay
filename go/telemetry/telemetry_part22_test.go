package telemetry

func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step10() {
	__ractx.v3.ServeHTTP(__ractx.v5, __ractx.v4)
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Cond12() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6IfInit13() {
	__ractx.v6 = __ractx.v1.Close()
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step15() {
	__ractx.v0.Fatalf("Close: %v", __ractx.v6)
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Then14() {
	__ractx._raf8e3b6f6Step15()
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6If11() {
	__ractx._raf8e3b6f6IfInit13()
	if __ractx._raf8e3b6f6Cond12() {
		__ractx._raf8e3b6f6Then14()
	}
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step16() {
	__ractx.v7 = readLines(__ractx.v0, __ractx.v1.Path())
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Cond18() bool {
	return len(__ractx.v7) != 1
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step20() {
	__ractx.v0.Fatalf("trace line count = %d, want 1", len(__ractx.v7))
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Then19() {
	__ractx._raf8e3b6f6Step20()
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6If17() {
	if __ractx._raf8e3b6f6Cond18() {
		__ractx._raf8e3b6f6Then19()
	}
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step21() {
	__ractx.v8 = decodeLine(__ractx.v0, __ractx.v7[0])
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Cond23() bool {
	return __ractx.v9
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6IfInit24() {
	_, __ractx.v9 = __ractx.v8["parentSpanId"]
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step26() {
	__ractx.v0.Fatalf("an invalid traceparent should not produce a parent span: %v", __ractx.v8["parentSpanId"])
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Then25() {
	__ractx._raf8e3b6f6Step26()
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6If22() {
	__ractx._raf8e3b6f6IfInit24()
	if __ractx._raf8e3b6f6Cond23() {
		__ractx._raf8e3b6f6Then25()
	}
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Cond28() bool {
	return __ractx.v10 != "bad.http"
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6IfInit29() {
	__ractx.v10 = stringField(__ractx.v0, __ractx.v8, "name")
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Step31() {
	__ractx.v0.Fatalf("name = %q, want bad.http", __ractx.v10)
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Then30() {
	__ractx._raf8e3b6f6Step31()
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6If27() {
	__ractx._raf8e3b6f6IfInit29()
	if __ractx._raf8e3b6f6Cond28() {
		__ractx._raf8e3b6f6Then30()
	}
}
func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6Cond33() bool {
	return __ractx.v11 != "SPAN_KIND_SERVER"
}
