package world

func (__ractx *_rae1ec51fCtx) _rae1ec51fIf15() {
	if __ractx._rae1ec51fCond16() {
		__ractx._rae1ec51fThen17()
	}
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fCond19() bool {
	return __ractx.v8 != 1
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep21() {
	__ractx.v0.Fatalf("round %d undid %d records, want 1", __ractx.v1, __ractx.v8)
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fThen20() {
	__ractx._rae1ec51fStep21()
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fIf18() {
	if __ractx._rae1ec51fCond19() {
		__ractx._rae1ec51fThen20()
	}
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep22() {
	__ractx.v10, __ractx.v4 = __ractx.v3.Records()
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fCond24() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep26() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fThen25() {
	__ractx._rae1ec51fStep26()
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fIf23() {
	if __ractx._rae1ec51fCond24() {
		__ractx._rae1ec51fThen25()
	}
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fInit28() {
	__ractx.v11 = len(__ractx.v10) - 1
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fCond29() bool {
	return __ractx.v11 >= 0
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fCond32() bool {
	return __ractx.v10[__ractx.v11].Kind != KindUndo
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fThen33() {
	panic(_rae1ec51fLoop{id: 2, breakLoop: false})
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fIf31() {
	if __ractx._rae1ec51fCond32() {
		__ractx._rae1ec51fThen33()
	}
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fCond35() bool {
	return len(__ractx.v10[__ractx.v11].Pairs) != 1 || __ractx.v10[__ractx.v11].Pairs[0].Forward.Path != "a.txt"
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep37() {
	__ractx.v0.Fatalf("round %d undid the wrong record: %+v", __ractx.v1, __ractx.v10[__ractx.v11])
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fThen36() {
	__ractx._rae1ec51fStep37()
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fIf34() {
	if __ractx._rae1ec51fCond35() {
		__ractx._rae1ec51fThen36()
	}
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fLoop30() {
	__ractx._rae1ec51fIf31()
	__ractx._rae1ec51fIf34()
	panic(_rae1ec51fLoop{id: 2, breakLoop: true})
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fPost38() {
	__ractx.v11--
}
