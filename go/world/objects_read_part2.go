package world

func (__ractx *_ra26d69d85Ctx) _ra26d69d85If14() {
	__ractx._ra26d69d85IfInit16()
	if __ractx._ra26d69d85Cond15() {
		__ractx._ra26d69d85Then17()
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Cond19() bool {
	return digestEqual(__ractx.v5, __ractx.v1)
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Then20() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v5, true, nil
		panic(_ra26d69d85Return)
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85If18() {
	if __ractx._ra26d69d85Cond19() {
		__ractx._ra26d69d85Then20()
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Then13() {
	__ractx._ra26d69d85If14()
	__ractx._ra26d69d85If18()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, false, ErrBlobCorrupt{Digest: __ractx.v1}
		panic(_ra26d69d85Return)
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85If11() {
	if __ractx._ra26d69d85Cond12() {
		__ractx._ra26d69d85Then13()
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Cond22() bool {
	return !digestEqual(__ractx.v5, __ractx.v1)
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85Then23() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, false, ErrBlobCorrupt{Digest: __ractx.v1}
		panic(_ra26d69d85Return)
	}
}
func (__ractx *_ra26d69d85Ctx) _ra26d69d85If21() {
	if __ractx._ra26d69d85Cond22() {
		__ractx._ra26d69d85Then23()
	}
}
func (__ractx *_ra26d69d85Ctx) execute() {
	__ractx._ra26d69d85If1()
	__ractx._ra26d69d85Step4()
	__ractx._ra26d69d85If5()
	__ractx._ra26d69d85If8()
	__ractx._ra26d69d85If11()
	__ractx._ra26d69d85If21()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v5, true, nil
		panic(_ra26d69d85Return)
	}
}

var _ra26d69d85Return = &struct{}{}

type _ra26d69d85Loop struct {
	id        int
	breakLoop bool
}

func _ra26d69d85RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra26d69d85RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra26d69d85Return {
		panic(value)
	}
}
func _ra26d69d85RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra26d69d85RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra26d69d85RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra26d69d85Loop)
	if !_ra26d69d85LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
