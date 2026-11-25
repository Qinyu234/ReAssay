package telemetry

func (__ractx *_raeccf1c57Ctx) _raeccf1c57IfInit41() {
	__ractx.v17 = stringField(__ractx.v0, __ractx.v14, "spanId")
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step43() {
	__ractx.v0.Fatalf("child spanId = %q, want %q", __ractx.v17, __ractx.v10)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Then42() {
	__ractx._raeccf1c57Step43()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57If39() {
	__ractx._raeccf1c57IfInit41()
	if __ractx._raeccf1c57Cond40() {
		__ractx._raeccf1c57Then42()
	}
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Cond45() bool {
	return __ractx.v18
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57IfInit46() {
	_, __ractx.v18 = __ractx.v13["parentSpanId"]
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step48() {
	__ractx.v0.Fatalf("the root span should not carry parentSpanId")
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Then47() {
	__ractx._raeccf1c57Step48()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57If44() {
	__ractx._raeccf1c57IfInit46()
	if __ractx._raeccf1c57Cond45() {
		__ractx._raeccf1c57Then47()
	}
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Cond50() bool {
	return __ractx.v19 != "STATUS_CODE_ERROR"
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57IfInit51() {
	__ractx.v19 = statusCode(__ractx.v0, __ractx.v14)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Step53() {
	__ractx.v0.Fatalf("child status.code = %q, want STATUS_CODE_ERROR", __ractx.v19)
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57Then52() {
	__ractx._raeccf1c57Step53()
}
func (__ractx *_raeccf1c57Ctx) _raeccf1c57If49() {
	__ractx._raeccf1c57IfInit51()
	if __ractx._raeccf1c57Cond50() {
		__ractx._raeccf1c57Then52()
	}
}
func (__ractx *_raeccf1c57Ctx) execute() {
	__ractx._raeccf1c57Step1()
	__ractx._raeccf1c57If2()
	__ractx._raeccf1c57Step6()
	__ractx._raeccf1c57Step7()
	__ractx._raeccf1c57Step8()
	__ractx._raeccf1c57Step9()
	__ractx._raeccf1c57If10()
	__ractx._raeccf1c57Step14()
	__ractx._raeccf1c57Step15()
	__ractx._raeccf1c57Step16()
	__ractx._raeccf1c57If17()
	__ractx._raeccf1c57Step22()
	__ractx._raeccf1c57If23()
	__ractx._raeccf1c57Step27()
	__ractx._raeccf1c57Step28()
	__ractx._raeccf1c57If29()
	__ractx._raeccf1c57If34()
	__ractx._raeccf1c57If39()
	__ractx._raeccf1c57If44()
	__ractx._raeccf1c57If49()
}

var _raeccf1c57Return = &struct{}{}

type _raeccf1c57Loop struct {
	id        int
	breakLoop bool
}

func _raeccf1c57RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
