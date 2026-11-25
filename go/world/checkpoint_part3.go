package world

func (__ractx *_raa04f51baCtx) _raa04f51baCaseBody29() {
	{
		__ractx.t1 = checkpointMove(__ractx.v0)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase30() bool {
	return _raa04f51baAny(func() bool {
		return __ractx.t5 == KindMkdir
	}, func() bool {
		return __ractx.t5 == KindRmdir
	})
}
func (__ractx *_raa04f51baCtx) _raa04f51baCaseBody31() {
	{
		__ractx.t1 = checkpointDirectory(__ractx.v0)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baSwitchDefault32() {
	{
		__ractx.t1 = unrecoverablePair(__ractx.v0, __ractx.v2.Path)
		panic(_raa04f51baReturn)
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase33() {
	if __ractx._raa04f51baCase30() {
		__ractx._raa04f51baCaseBody31()
		return
	} else {
		__ractx._raa04f51baSwitchDefault32()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase34() {
	if __ractx._raa04f51baCase28() {
		__ractx._raa04f51baCaseBody29()
		return
	} else {
		__ractx._raa04f51baCase33()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase35() {
	if __ractx._raa04f51baCase26() {
		__ractx._raa04f51baCaseBody27()
		return
	} else {
		__ractx._raa04f51baCase34()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase36() {
	if __ractx._raa04f51baCase24() {
		__ractx._raa04f51baCaseBody25()
		return
	} else {
		__ractx._raa04f51baCase35()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase37() {
	if __ractx._raa04f51baCase22() {
		__ractx._raa04f51baCaseBody23()
		return
	} else {
		__ractx._raa04f51baCase36()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase38() {
	if __ractx._raa04f51baCase17() {
		__ractx._raa04f51baCaseBody18()
		return
	} else {
		__ractx._raa04f51baCase37()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase39() {
	if __ractx._raa04f51baCase15() {
		__ractx._raa04f51baCaseBody16()
		return
	} else {
		__ractx._raa04f51baCase38()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase40() {
	if __ractx._raa04f51baCase10() {
		__ractx._raa04f51baCaseBody11()
		return
	} else {
		__ractx._raa04f51baCase39()
	}
}
func (__ractx *_raa04f51baCtx) _raa04f51baCase41() {
	if __ractx._raa04f51baCase8() {
		__ractx._raa04f51baCaseBody9()
		return
	} else {
		__ractx._raa04f51baCase40()
	}
}
