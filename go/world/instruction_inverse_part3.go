package world

import "fmt"

func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody30() {
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindExtEffectUndo, Path: __ractx.v0.Path, Note: __ractx.v0.Note}, nil
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case31() bool {
	return __ractx.t8 == KindExtEffectUndo
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476CaseBody32() {
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindExtEffect, Path: __ractx.v0.Path, Note: __ractx.v0.Note}, nil
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476SwitchDefault33() {
	{
		__ractx.t2, __ractx.t3 = Op{}, fmt.Errorf("unregistered command kind: %s", __ractx.v0.Kind)
		panic(_ra9fb6c476Return)
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case34() {
	if __ractx._ra9fb6c476Case31() {
		__ractx._ra9fb6c476CaseBody32()
		return
	} else {
		__ractx._ra9fb6c476SwitchDefault33()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case35() {
	if __ractx._ra9fb6c476Case29() {
		__ractx._ra9fb6c476CaseBody30()
		return
	} else {
		__ractx._ra9fb6c476Case34()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case36() {
	if __ractx._ra9fb6c476Case27() {
		__ractx._ra9fb6c476CaseBody28()
		return
	} else {
		__ractx._ra9fb6c476Case35()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case37() {
	if __ractx._ra9fb6c476Case25() {
		__ractx._ra9fb6c476CaseBody26()
		return
	} else {
		__ractx._ra9fb6c476Case36()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case38() {
	if __ractx._ra9fb6c476Case23() {
		__ractx._ra9fb6c476CaseBody24()
		return
	} else {
		__ractx._ra9fb6c476Case37()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case39() {
	if __ractx._ra9fb6c476Case21() {
		__ractx._ra9fb6c476CaseBody22()
		return
	} else {
		__ractx._ra9fb6c476Case38()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case40() {
	if __ractx._ra9fb6c476Case19() {
		__ractx._ra9fb6c476CaseBody20()
		return
	} else {
		__ractx._ra9fb6c476Case39()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case41() {
	if __ractx._ra9fb6c476Case17() {
		__ractx._ra9fb6c476CaseBody18()
		return
	} else {
		__ractx._ra9fb6c476Case40()
	}
}
func (__ractx *_ra9fb6c476Ctx) _ra9fb6c476Case42() {
	if __ractx._ra9fb6c476Case15() {
		__ractx._ra9fb6c476CaseBody16()
		return
	} else {
		__ractx._ra9fb6c476Case41()
	}
}
