package perm

func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Step16() {
	__ractx.v0.Fatal("another workspace should be rejected")
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Then15() {
	__ractx._rab9f1a3a2Step16()
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2If12() {
	__ractx._rab9f1a3a2IfInit14()
	if __ractx._rab9f1a3a2Cond13() {
		__ractx._rab9f1a3a2Then15()
	}
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Cond18() bool {
	return __ractx.v5 == nil
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2IfInit19() {
	__ractx.v5 = __ractx.v1.Allows(KindConfigure, Scope{WorkspaceID: "ws-1",
		PathPrefix: "src", SessionID: "sess-1", ConfigurationID: "cfg-1"})
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Step21() {
	__ractx.v0.Fatal("not having the configure kind should be rejected")
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Then20() {
	__ractx._rab9f1a3a2Step21()
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2If17() {
	__ractx._rab9f1a3a2IfInit19()
	if __ractx._rab9f1a3a2Cond18() {
		__ractx._rab9f1a3a2Then20()
	}
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Cond23() bool {
	return __ractx.v6 == nil
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2IfInit24() {
	__ractx.v6 = __ractx.v1.Allows(Kind("root"), Scope{})
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Step26() {
	__ractx.v0.Fatal("an unknown kind should be rejected")
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2Then25() {
	__ractx._rab9f1a3a2Step26()
}
func (__ractx *_rab9f1a3a2Ctx) _rab9f1a3a2If22() {
	__ractx._rab9f1a3a2IfInit24()
	if __ractx._rab9f1a3a2Cond23() {
		__ractx._rab9f1a3a2Then25()
	}
}
func (__ractx *_rab9f1a3a2Ctx) execute() {
	__ractx._rab9f1a3a2Step1()
	__ractx._rab9f1a3a2If2()
	__ractx._rab9f1a3a2If7()
	__ractx._rab9f1a3a2If12()
	__ractx._rab9f1a3a2If17()
	__ractx._rab9f1a3a2If22()
}

var _rab9f1a3a2Return = &struct{}{}

type _rab9f1a3a2Loop struct {
	id        int
	breakLoop bool
}

func _rab9f1a3a2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab9f1a3a2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab9f1a3a2Return {
		panic(value)
	}
}
func _rab9f1a3a2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab9f1a3a2RecoverLoop(id, recover())
	}()
	fn()
	return
}
