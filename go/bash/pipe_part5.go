package bash

import "errors"

func (__ractx *_raceec8d5eCtx) _raceec8d5eCaseBody6() {
	__ractx._raceec8d5eIf7()
	{
		__ractx.t1, __ractx.t2 = stage{verb: "cat"}, nil
		panic(_raceec8d5eReturn)
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase10() bool {
	return __ractx.t4 == "grep"
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCaseBody11() {
	{
		__ractx.t1, __ractx.t2 = parseGrepFilter(__ractx.v0[1:])
		panic(_raceec8d5eReturn)
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase12() bool {
	return __ractx.t4 == "sort"
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCaseBody13() {
	{
		__ractx.t1, __ractx.t2 = parseSortFilter(__ractx.v0[1:])
		panic(_raceec8d5eReturn)
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase14() bool {
	return __ractx.t4 == "uniq"
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCaseBody15() {
	{
		__ractx.t1, __ractx.t2 = parseUniqFilter(__ractx.v0[1:])
		panic(_raceec8d5eReturn)
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase16() bool {
	return __ractx.t4 == "cut"
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCaseBody17() {
	{
		__ractx.t1, __ractx.t2 = parseCutFilter(__ractx.v0[1:])
		panic(_raceec8d5eReturn)
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase18() bool {
	return _raceec8d5eAny(func() bool {
		return __ractx.t4 == "head"
	}, func() bool {
		return __ractx.t4 == "tail"
	})
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCaseBody19() {
	{
		__ractx.t1, __ractx.t2 = parseHeadTailFilter(__ractx.v0[0], __ractx.v0[1:])
		panic(_raceec8d5eReturn)
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase20() bool {
	return __ractx.t4 == "wc"
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCaseBody21() {
	{
		__ractx.t1, __ractx.t2 = parseWcFilter(__ractx.v0[1:])
		panic(_raceec8d5eReturn)
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase22() bool {
	return __ractx.t4 == "tee"
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCaseBody23() {
	{
		__ractx.t1, __ractx.t2 = stage{},
			errors.New("tee is not implemented yet; write the stage output with a redirect instead")
		panic(_raceec8d5eReturn)
	}
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eSwitchEnd24() {
}
func (__ractx *_raceec8d5eCtx) _raceec8d5eCase25() {
	if __ractx._raceec8d5eCase22() {
		__ractx._raceec8d5eCaseBody23()
		return
	} else {
		__ractx._raceec8d5eSwitchEnd24()
	}
}
