package world

func (w *World) MergeExternal(before *Snapshot, after *Snapshot) (result1 []Pair, result2 error) {
	__ractx := &_ra1c41b764Ctx{v0: w, v1: before, v2: after}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_ra1c41b764RecoverReturn(value)
	}()
	defer func() {
		_ra1c41b764RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra1c41b764Ctx struct {
	v0     *World
	v1     *Snapshot
	v2     *Snapshot
	t3     []Pair
	t4     error
	v5     Diff
	v6     []Pair
	v7     map[string]bool
	v8     map[string]bool
	v9     error
	v10    error
	v11    error
	defers []func()
}

func (__ractx *_ra1c41b764Ctx) _ra1c41b764Step1() {
	__ractx.v5 = Compare(__ractx.v1, __ractx.v2)
	__ractx.v6 = make([]Pair, 0, len(__ractx.v5.Added)+len(__ractx.v5.Changed)+len(__ractx.v5.Removed))
	__ractx.v7, __ractx.v8 = mergeRenames(__ractx.v1, __ractx.v2, __ractx.v5, &__ractx.v6)
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764Cond3() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764IfInit4() {
	__ractx.v9 = mergeChanged(__ractx.v0, __ractx.v1, __ractx.v5.Changed, &__ractx.v6)
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764Then5() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v6, __ractx.v9
		panic(_ra1c41b764Return)
	}
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764If2() {
	__ractx._ra1c41b764IfInit4()
	if __ractx._ra1c41b764Cond3() {
		__ractx._ra1c41b764Then5()
	}
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764Cond7() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764IfInit8() {
	__ractx.v10 = mergeAdded(__ractx.v0, __ractx.v5.Added, __ractx.v8, &__ractx.v6)
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764Then9() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v6, __ractx.v10
		panic(_ra1c41b764Return)
	}
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764If6() {
	__ractx._ra1c41b764IfInit8()
	if __ractx._ra1c41b764Cond7() {
		__ractx._ra1c41b764Then9()
	}
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764Cond11() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764IfInit12() {
	__ractx.v11 = mergeRemoved(__ractx.v0, __ractx.v1, __ractx.v5.Removed, __ractx.v7, &__ractx.v6)
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764Then13() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v6, __ractx.v11
		panic(_ra1c41b764Return)
	}
}
func (__ractx *_ra1c41b764Ctx) _ra1c41b764If10() {
	__ractx._ra1c41b764IfInit12()
	if __ractx._ra1c41b764Cond11() {
		__ractx._ra1c41b764Then13()
	}
}
