package bash

func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase26() bool {
	return __ractx.t8 == "diff"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody27() {
	{
		__ractx.t1, __ractx.t2 = parseDiff(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase28() bool {
	return __ractx.t8 == "pwd"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody29() {
	{
		__ractx.t1, __ractx.t2 = parsePwd(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase30() bool {
	return _rabcf11a6dAny(func() bool {
		return __ractx.t8 == "touch"
	}, func() bool {
		return __ractx.t8 == "rm"
	}, func() bool {
		return __ractx.t8 == "rmdir"
	})
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody31() {
	{
		__ractx.t1, __ractx.t2 = parseOnePath(__ractx.v5, __ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase32() bool {
	return __ractx.t8 == "mkdir"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody33() {
	{
		__ractx.t1, __ractx.t2 = parseMkdir(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase34() bool {
	return _rabcf11a6dAny(func() bool {
		return __ractx.t8 == "cp"
	}, func() bool {
		return __ractx.t8 == "mv"
	})
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody35() {
	{
		__ractx.t1, __ractx.t2 = parseTwoPaths(__ractx.v5, __ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase36() bool {
	return __ractx.t8 == "sed"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody37() {
	{
		__ractx.t1, __ractx.t2 = parseSedStep(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase38() bool {
	return __ractx.t8 == "cd"
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCaseBody39() {
	{
		__ractx.t1, __ractx.t2 = parseCd(__ractx.v6)
		panic(_rabcf11a6dReturn)
	}
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dSwitchEnd40() {
}
func (__ractx *_rabcf11a6dCtx) _rabcf11a6dCase41() {
	if __ractx._rabcf11a6dCase38() {
		__ractx._rabcf11a6dCaseBody39()
		return
	} else {
		__ractx._rabcf11a6dSwitchEnd40()
	}
}
