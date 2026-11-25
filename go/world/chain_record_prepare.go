package world

func (c *Chain) prepareRecordLocked(cmd, call, group string,
	stage int, kind string, meta RecordMeta, pairs []Pair) (result1 Record, result2 error) {
	__ractx := &_ra6a1ba2f1Ctx{v0: c, v1: cmd, v2: call, v3: group, v4: stage, v5: kind, v6: meta, v7: pairs}
	defer func() {
		value := recover()
		result1 = __ractx.t8
		result2 = __ractx.t9
		_ra6a1ba2f1RecoverReturn(value)
	}()
	defer func() {
		_ra6a1ba2f1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6a1ba2f1Ctx struct {
	v0     *Chain
	v1     string
	v2     string
	v3     string
	v4     int
	v5     string
	v6     RecordMeta
	v7     []Pair
	t8     Record
	t9     error
	v10    []Pair
	v11    int
	v12    Pair
	v13    error
	v14    []Record
	v15    error
	v16    error
	v17    string
	v18    Record
	v19    string
	defers []func()
	t21    []Pair
}

func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Cond2() bool {
	return __ractx.v0.appendFailure != nil
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Then3() {
	{
		__ractx.t8, __ractx.t9 = Record{}, __ractx.v0.appendFailure
		panic(_ra6a1ba2f1Return)
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1If1() {
	if __ractx._ra6a1ba2f1Cond2() {
		__ractx._ra6a1ba2f1Then3()
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Step4() {
	__ractx.v10 = __ractx.v7
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Cond6() bool {
	return __ractx.v5 == KindUndo
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Step8() {
	__ractx.v10 = make([]Pair, len(__ractx.v7))
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1RangeValue10() {
	__ractx.t21 = __ractx.v7
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Step12() {
	__ractx.v10[__ractx.v11] = Pair{Forward: __ractx.v12.Inverse, Inverse: __ractx.v12.Forward}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Loop11() {
	__ractx._ra6a1ba2f1Step12()
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Range9() {
	__ractx._ra6a1ba2f1RangeValue10()
	for __ractx.v11, __ractx.v12 = range __ractx.t21 {
		if _ra6a1ba2f1RunLoop(1, func() {
			__ractx._ra6a1ba2f1Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Then7() {
	__ractx._ra6a1ba2f1Step8()
	__ractx._ra6a1ba2f1Range9()
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1If5() {
	if __ractx._ra6a1ba2f1Cond6() {
		__ractx._ra6a1ba2f1Then7()
	}
}
func (__ractx *_ra6a1ba2f1Ctx) _ra6a1ba2f1Cond14() bool {
	return __ractx.v13 != nil
}
