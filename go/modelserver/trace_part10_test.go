package modelserver_test

func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond124() bool {
	return len(__ractx.v26) != 4 || __ractx.v26[0] != "00"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step126() {
	__ractx.v0.Fatalf("upstream traceparent = %q", __ractx.v25)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then125() {
	__ractx._raafe7ace6Step126()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If123() {
	if __ractx._raafe7ace6Cond124() {
		__ractx._raafe7ace6Then125()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond128() bool {
	return __ractx.v26[1] != __ractx.v11.TraceID || __ractx.v26[2] != __ractx.v11.SpanID
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step130() {
	__ractx.v0.Errorf("upstream traceparent = %q, want trace=%s span=%s",
		__ractx.v25, __ractx.v11.TraceID, __ractx.v11.SpanID)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then129() {
	__ractx._raafe7ace6Step130()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If127() {
	if __ractx._raafe7ace6Cond128() {
		__ractx._raafe7ace6Then129()
	}
}
func (__ractx *_raafe7ace6Ctx) execute() {
	__ractx._raafe7ace6Step1()
	__ractx._raafe7ace6Step2()
	__ractx._raafe7ace6Step3()
	__ractx._raafe7ace6If4()
	__ractx._raafe7ace6Step8()
	__ractx._raafe7ace6Step9()
	__ractx._raafe7ace6Step10()
	__ractx._raafe7ace6Step11()
	__ractx._raafe7ace6Step12()
	__ractx._raafe7ace6If13()
	__ractx._raafe7ace6Step17()
	__ractx._raafe7ace6Step18()
	__ractx._raafe7ace6Step19()
	__ractx._raafe7ace6Step20()
	__ractx._raafe7ace6If21()
	__ractx._raafe7ace6Step25()
	__ractx._raafe7ace6If26()
	__ractx._raafe7ace6Step31()
	__ractx._raafe7ace6If32()
	__ractx._raafe7ace6Step36()
	{
		__ractx.v11 = *new(*modelTraceSpan)
		__ractx.v12 = *new(*modelTraceSpan)
	}
	__ractx._raafe7ace6Range37()
	__ractx._raafe7ace6If50()
	__ractx._raafe7ace6If54()
	__ractx._raafe7ace6If58()
	__ractx._raafe7ace6If62()
	__ractx._raafe7ace6If66()
	__ractx._raafe7ace6If71()
	__ractx._raafe7ace6If76()
	__ractx._raafe7ace6If81()
	__ractx._raafe7ace6If86()
	__ractx._raafe7ace6If91()
	__ractx._raafe7ace6If96()
	__ractx._raafe7ace6If101()
	__ractx._raafe7ace6If106()
	__ractx._raafe7ace6If111()
	__ractx._raafe7ace6If116()
	__ractx._raafe7ace6Step121()
	__ractx._raafe7ace6Step122()
	__ractx._raafe7ace6If123()
	__ractx._raafe7ace6If127()
}

var _raafe7ace6Return = &struct{}{}

type _raafe7ace6Loop struct {
	id        int
	breakLoop bool
}

func _raafe7ace6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raafe7ace6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raafe7ace6Return {
		panic(value)
	}
}
