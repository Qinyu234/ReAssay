package bash

func (__ractx *_rabcf11a6dCtx) _rabcf11a6dIf5() {
	if __ractx._rabcf11a6dCond6() {
		__ractx._rabcf11a6dThen7()
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dStep8() {
	__ractx.v5, __ractx.v6 = __ractx.v3[0], __ractx.v3[1:]
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase10() bool {
	return __ractx.t8 == "echo"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody11() {
	{
		__ractx.t1, __ractx.t2 = parseEcho(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase12() bool {
	return __ractx.t8 == "cat"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody13() {
	{
		__ractx.t1, __ractx.t2 = parseCat(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase14() bool {
	return __ractx.t8 == "ls"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody15() {
	{
		__ractx.t1, __ractx.t2 = parseLs(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase16() bool {
	return __ractx.t8 == "grep"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody17() {
	{
		__ractx.t1, __ractx.t2 = parseGrep(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase18() bool {
	return __ractx.t8 == "head"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody19() {
	{
		__ractx.t1, __ractx.t2 = parseHeadTail(__ractx.v6, false)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase20() bool {
	return __ractx.t8 == "tail"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody21() {
	{
		__ractx.t1, __ractx.t2 = parseHeadTail(__ractx.v6, true)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase22() bool {
	return __ractx.t8 == "wc"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody23() {
	{
		__ractx.t1, __ractx.t2 = parseWc(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase24() bool {
	return __ractx.t8 == "find"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody25() {
	{
		__ractx.t1, __ractx.t2 = parseFind(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
