package llm

func encodeGemini(req Request, stream bool) (result1 []byte, result2 string, result3 error) {
	__ractx := &_ra6b7d942aCtx{v0: req, v1: stream}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra6b7d942aRecoverReturn(value)
	}()
	defer func() {
		_ra6b7d942aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6b7d942aCtx struct {
	v0     Request
	v1     bool
	t2     []byte
	t3     string
	t4     error
	v5     geminiBody
	v6     Message
	v7     string
	v8     []byte
	v9     error
	v10    string
	defers []func()
	t12    []Message
}

func (__ractx *_ra6b7d942aCtx) _ra6b7d942aStep1() {
	__ractx.v5 = geminiBody{}
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aCond3() bool {
	return __ractx.v0.System != ""
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aStep5() {
	__ractx.v5.SystemInstruction = &geminiContent{Parts: []geminiPart{{Text: __ractx.v0.System}}}
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aThen4() {
	__ractx._ra6b7d942aStep5()
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aIf2() {
	if __ractx._ra6b7d942aCond3() {
		__ractx._ra6b7d942aThen4()
	}
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aRangeValue7() {
	__ractx.t12 = __ractx.v0.Messages
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aStep9() {
	__ractx.v7 = __ractx.v6.Role
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aCond11() bool {
	return __ractx.v7 == "assistant"
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aStep13() {
	__ractx.v7 = "model"
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aThen12() {
	__ractx._ra6b7d942aStep13()
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aIf10() {
	if __ractx._ra6b7d942aCond11() {
		__ractx._ra6b7d942aThen12()
	}
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aStep14() {
	__ractx.v5.Contents = append(__ractx.v5.Contents,
		geminiContent{Role: __ractx.v7, Parts: []geminiPart{{Text: __ractx.v6.Text}}})
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aLoop8() {
	__ractx._ra6b7d942aStep9()
	__ractx._ra6b7d942aIf10()
	__ractx._ra6b7d942aStep14()
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aRange6() {
	__ractx._ra6b7d942aRangeValue7()
	for _, __ractx.v6 = range __ractx.t12 {
		if _ra6b7d942aRunLoop(1, func() {
			__ractx._ra6b7d942aLoop8()
		}) {
			return
		}
	}
}
