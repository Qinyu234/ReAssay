package world

import "fmt"

func (__ractx *_rafe1c999eCtx) _rafe1c999eThen33() {
	{
		__ractx.t2 = fmt.Errorf("ext.effect_undo has no readable Note; refusing to guess a compensation: %w", __ractx.v6)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eIf31() {
	if __ractx._rafe1c999eCond32() {
		__ractx._rafe1c999eThen33()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCaseBody29() {
	__ractx._rafe1c999eStep30()
	__ractx._rafe1c999eIf31()
	{
		__ractx.t2 = irreversibleError(__ractx.v5)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eSwitchDefault34() {
	{
		__ractx.t2 = fmt.Errorf("unregistered command kind: %s", __ractx.v0.Kind)
		panic(_rafe1c999eReturn)
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase35() {
	if __ractx._rafe1c999eCase28() {
		__ractx._rafe1c999eCaseBody29()
		return
	} else {
		__ractx._rafe1c999eSwitchDefault34()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase36() {
	if __ractx._rafe1c999eCase26() {
		__ractx._rafe1c999eCaseBody27()
		return
	} else {
		__ractx._rafe1c999eCase35()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase37() {
	if __ractx._rafe1c999eCase24() {
		__ractx._rafe1c999eCaseBody25()
		return
	} else {
		__ractx._rafe1c999eCase36()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase38() {
	if __ractx._rafe1c999eCase22() {
		__ractx._rafe1c999eCaseBody23()
		return
	} else {
		__ractx._rafe1c999eCase37()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase39() {
	if __ractx._rafe1c999eCase20() {
		__ractx._rafe1c999eCaseBody21()
		return
	} else {
		__ractx._rafe1c999eCase38()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase40() {
	if __ractx._rafe1c999eCase14() {
		__ractx._rafe1c999eCaseBody15()
		return
	} else {
		__ractx._rafe1c999eCase39()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase41() {
	if __ractx._rafe1c999eCase12() {
		__ractx._rafe1c999eCaseBody13()
		return
	} else {
		__ractx._rafe1c999eCase40()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase42() {
	if __ractx._rafe1c999eCase10() {
		__ractx._rafe1c999eCaseBody11()
		return
	} else {
		__ractx._rafe1c999eCase41()
	}
}
func (__ractx *_rafe1c999eCtx) _rafe1c999eCase43() {
	if __ractx._rafe1c999eCase8() {
		__ractx._rafe1c999eCaseBody9()
		return
	} else {
		__ractx._rafe1c999eCase42()
	}
}
