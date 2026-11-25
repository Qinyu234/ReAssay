package world

func minimalSplice(prior, content []byte) (off, drop uint64, insert []byte, ok bool) {
	__ractx := &_rab7f20808Ctx{v0: prior, v1: content}
	defer func() {
		value := recover()
		off = __ractx.v2
		drop = __ractx.v3
		insert = __ractx.v4
		ok = __ractx.v5
		_rab7f20808RecoverReturn(value)
	}()
	defer func() {
		_rab7f20808RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rab7f20808Ctx struct {
	v0     []byte
	v1     []byte
	v2     uint64
	v3     uint64
	v4     []byte
	v5     bool
	v6     int
	v7     int
	defers []func()
}

func (__ractx *_rab7f20808Ctx) _rab7f20808Step1() {
	__ractx.v6 = 0
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Cond3() bool {
	return _raAll(func() bool {
		return __ractx.v6 < len(__ractx.v0)
	}, func() bool {
		return __ractx.v6 < len(__ractx.v1)
	}, func() bool {
		return __ractx.v0[__ractx.v6] == __ractx.v1[__ractx.v6]
	})
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Step5() {
	__ractx.v6++
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Loop4() {
	__ractx._rab7f20808Step5()
}
func (__ractx *_rab7f20808Ctx) _rab7f20808For2() {
	for __ractx._rab7f20808Cond3() {
		if _rab7f20808RunLoop(1, func() {
			__ractx._rab7f20808Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Step6() {
	__ractx.v7 = 0
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Cond8() bool {
	return _raAll(func() bool {
		return __ractx.v7 < len(__ractx.v0)-__ractx.v6
	}, func() bool {
		return __ractx.v7 <
			len(__ractx.v1)-__ractx.v6
	}, func() bool {
		return __ractx.v0[len(__ractx.v0)-1-__ractx.v7] == __ractx.v1[len(__ractx.v1)-1-__ractx.v7]
	})
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Step10() {
	__ractx.v7++
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Loop9() {
	__ractx._rab7f20808Step10()
}
func (__ractx *_rab7f20808Ctx) _rab7f20808For7() {
	for __ractx._rab7f20808Cond8() {
		if _rab7f20808RunLoop(2, func() {
			__ractx._rab7f20808Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Step11() {
	__ractx.v3 = uint64(len(__ractx.v0) - __ractx.v6 - __ractx.v7)
	__ractx.v4 = __ractx.v1[__ractx.v6 : len(__ractx.v1)-__ractx.v7]
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Cond13() bool {
	return len(__ractx.v4) > 0
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Then14() {
	{
		__ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5 = uint64(__ractx.v6), __ractx.v3, __ractx.v4, true
		panic(_rab7f20808Return)
	}
}
func (__ractx *_rab7f20808Ctx) _rab7f20808If12() {
	if __ractx._rab7f20808Cond13() {
		__ractx._rab7f20808Then14()
	}
}
func (__ractx *_rab7f20808Ctx) _rab7f20808Cond16() bool {
	return __ractx.v6 > 0
}
