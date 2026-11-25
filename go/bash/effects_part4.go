package bash

func (__ractx *_ra3ab42009Ctx) _ra3ab42009Step22() {
	__ractx.v9.valid = true
	__ractx.v9.images = __ractx.v10
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Then21() {
	__ractx._ra3ab42009Step22()
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009If18() {
	__ractx._ra3ab42009IfInit20()
	if __ractx._ra3ab42009Cond19() {
		__ractx._ra3ab42009Then21()
	}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Cond24() bool {
	return __ractx.v13
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009IfInit25() {
	__ractx.v12, __ractx.v13 = runObserve(__ractx.v0, __ractx.v2, "docker", "ps", "-a", "--format", "{{.ID}} {{.Names}}")
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Step27() {
	__ractx.v9.valid = true
	__ractx.v9.containers = __ractx.v12
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Then26() {
	__ractx._ra3ab42009Step27()
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009If23() {
	__ractx._ra3ab42009IfInit25()
	if __ractx._ra3ab42009Cond24() {
		__ractx._ra3ab42009Then26()
	}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009CaseBody16() {
	__ractx._ra3ab42009Step17()
	__ractx._ra3ab42009If18()
	__ractx._ra3ab42009If23()
	{
		__ractx.t3 = __ractx.v9
		panic(_ra3ab42009Return)
	}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Case28() bool {
	return __ractx.t15 == "net"
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009CaseBody29() {
	{
		__ractx.t3 = resourceState{valid: true}
		panic(_ra3ab42009Return)
	}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009SwitchEnd30() {
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Case31() {
	if __ractx._ra3ab42009Case28() {
		__ractx._ra3ab42009CaseBody29()
		return
	} else {
		__ractx._ra3ab42009SwitchEnd30()
	}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Case32() {
	if __ractx._ra3ab42009Case15() {
		__ractx._ra3ab42009CaseBody16()
		return
	} else {
		__ractx._ra3ab42009Case31()
	}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Case33() {
	if __ractx._ra3ab42009Case2() {
		__ractx._ra3ab42009CaseBody3()
		return
	} else {
		__ractx._ra3ab42009Case32()
	}
}
func (__ractx *_ra3ab42009Ctx) _ra3ab42009Switch1() {
	__ractx.t15 = __ractx.v1
	__ractx._ra3ab42009Case33()
}
func (__ractx *_ra3ab42009Ctx) execute() {
	__ractx._ra3ab42009Switch1()
	{
		__ractx.t3 = resourceState{}
		panic(_ra3ab42009Return)
	}
}
