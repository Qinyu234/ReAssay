package world

func restoreOfRestore(w *World, o Op) (result1 Op, result2 error) {
	__ractx := &_ra4c833a96Ctx{v0: w, v1: o}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra4c833a96RecoverReturn(value)
	}()
	defer func() {
		_ra4c833a96RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra4c833a96Ctx struct {
	v0     *World
	v1     Op
	t2     Op
	t3     error
	v4     []byte
	v5     error
	v6     Doc
	v7     int
	v8     uint64
	v9     Op
	defers []func()
}

func (__ractx *_ra4c833a96Ctx) _ra4c833a96Step1() {
	__ractx.v4, __ractx.v5 = __ractx.v0.ReadBytes(__ractx.v1.Path)
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Then4() {
	{
		__ractx.t2, __ractx.t3 = Op{}, __ractx.v5
		panic(_ra4c833a96Return)
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96If2() {
	if __ractx._ra4c833a96Cond3() {
		__ractx._ra4c833a96Then4()
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Step5() {
	__ractx.v6, __ractx.v5 = ParseDoc(__ractx.v4)
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Cond7() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Then8() {
	{
		__ractx.t2, __ractx.t3 = Op{}, __ractx.v5
		panic(_ra4c833a96Return)
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96If6() {
	if __ractx._ra4c833a96Cond7() {
		__ractx._ra4c833a96Then8()
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Step9() {
	__ractx.v7, __ractx.v5 = locateBlock(__ractx.v6, __ractx.v1.Post, __ractx.v1.Anchor, __ractx.v1.Hint)
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Cond11() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Then12() {
	{
		__ractx.t2, __ractx.t3 = Op{}, __ractx.v5
		panic(_ra4c833a96Return)
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96If10() {
	if __ractx._ra4c833a96Cond11() {
		__ractx._ra4c833a96Then12()
	}
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Step13() {
	__ractx.v8 = uint64(__ractx.v7) + 1
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96Case15() bool {
	return len(__ractx.v1.Post) == 0
}
func (__ractx *_ra4c833a96Ctx) _ra4c833a96CaseBody16() {
	{
		__ractx.t2, __ractx.t3 = Op{Kind: KindSedRestore, Path: __ractx.v1.Path, Post: __ractx.v1.Pre, Hint: __ractx.v8}, nil
		panic(_ra4c833a96Return)
	}
}
