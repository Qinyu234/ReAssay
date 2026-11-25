package world

func (__ractx *_raa39a6129Ctx) _raa39a6129RangeValue3() {
	__ractx.t11 = __ractx.v2.Removed
}
func (__ractx *_raa39a6129Ctx) _raa39a6129RangeValue6() {
	__ractx.t12 = __ractx.v2.Added
}
func (__ractx *_raa39a6129Ctx) _raa39a6129Cond9() bool {
	return __ractx.v7[__ractx.v9] || __ractx.v0.Files[__ractx.v8] != __ractx.v1.Files[__ractx.v9]
}
func (__ractx *_raa39a6129Ctx) _raa39a6129Then10() {
	panic(_raa39a6129Loop{id: 2, breakLoop: false})
}
func (__ractx *_raa39a6129Ctx) _raa39a6129If8() {
	if __ractx._raa39a6129Cond9() {
		__ractx._raa39a6129Then10()
	}
}
func (__ractx *_raa39a6129Ctx) _raa39a6129Step11() {
	__ractx.v7[__ractx.v9] = true
	__ractx.v6[__ractx.v8] = true
	*__ractx.v3 = append(*__ractx.v3, Pair{Forward: Op{Kind: KindMv,
		Src: __ractx.v8, Dst: __ractx.v9}, Inverse: Op{Kind: KindMv, Src: __ractx.v9, Dst: __ractx.v8}})
}
func (__ractx *_raa39a6129Ctx) _raa39a6129Loop7() {
	__ractx._raa39a6129If8()
	__ractx._raa39a6129Step11()
	panic(_raa39a6129Loop{id: 2, breakLoop: true})
}
func (__ractx *_raa39a6129Ctx) _raa39a6129Range5() {
	__ractx._raa39a6129RangeValue6()
	for _, __ractx.v9 = range __ractx.t12 {
		if _raa39a6129RunLoop(2, func() {
			__ractx._raa39a6129Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_raa39a6129Ctx) _raa39a6129Loop4() {
	__ractx._raa39a6129Range5()
}
func (__ractx *_raa39a6129Ctx) _raa39a6129Range2() {
	__ractx._raa39a6129RangeValue3()
	for _, __ractx.v8 = range __ractx.t11 {
		if _raa39a6129RunLoop(1, func() {
			__ractx._raa39a6129Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_raa39a6129Ctx) execute() {
	__ractx._raa39a6129Step1()
	__ractx._raa39a6129Range2()
	{
		__ractx.t4, __ractx.t5 = __ractx.v6, __ractx.v7
		panic(_raa39a6129Return)
	}
}

var _raa39a6129Return = &struct{}{}

type _raa39a6129Loop struct {
	id        int
	breakLoop bool
}

func _raa39a6129RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa39a6129RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa39a6129Return {
		panic(value)
	}
}
func _raa39a6129RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa39a6129RecoverLoop(id, recover())
	}()
	fn()
	return
}
