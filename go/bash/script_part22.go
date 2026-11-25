package bash

func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody13() {
	{
		__ractx.t1 = "||"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase14() bool {
	return __ractx.t3 == Semi
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody15() {
	{
		__ractx.t1 = ";"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase16() bool {
	return __ractx.t3 == LParen
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody17() {
	{
		__ractx.t1 = "("
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase18() bool {
	return __ractx.t3 == RParen
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody19() {
	{
		__ractx.t1 = ")"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase20() bool {
	return __ractx.t3 == LBrace
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody21() {
	{
		__ractx.t1 = "{"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase22() bool {
	return __ractx.t3 == RBrace
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody23() {
	{
		__ractx.t1 = "}"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase24() bool {
	return __ractx.t3 == Bang
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCaseBody25() {
	{
		__ractx.t1 = "!"
		panic(_raf8b42cfaReturn)
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaSwitchEnd26() {
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase27() {
	if __ractx._raf8b42cfaCase24() {
		__ractx._raf8b42cfaCaseBody25()
		return
	} else {
		__ractx._raf8b42cfaSwitchEnd26()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase28() {
	if __ractx._raf8b42cfaCase22() {
		__ractx._raf8b42cfaCaseBody23()
		return
	} else {
		__ractx._raf8b42cfaCase27()
	}
}
func (__ractx *_raf8b42cfaCtx) _raf8b42cfaCase29() {
	if __ractx._raf8b42cfaCase20() {
		__ractx._raf8b42cfaCaseBody21()
		return
	} else {
		__ractx._raf8b42cfaCase28()
	}
}
