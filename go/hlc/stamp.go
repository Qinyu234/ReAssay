package hlc

type Stamp struct {
	Wall    int64
	Counter uint32
	Node    string
}

func Compare(a, b Stamp) (result1 int) {
	__ractx := &_ra6da6e77aCtx{v0: a, v1: b}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra6da6e77aRecoverReturn(value)
	}()
	defer func() {
		_ra6da6e77aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra6da6e77aCtx struct {
	v0     Stamp
	v1     Stamp
	t2     int
	defers []func()
}

func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase2() bool {
	return __ractx.v0.Wall < __ractx.v1.Wall
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCaseBody3() {
	{
		__ractx.t2 = -1
		panic(_ra6da6e77aReturn)
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase4() bool {
	return __ractx.v0.Wall > __ractx.v1.Wall
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCaseBody5() {
	{
		__ractx.t2 = 1
		panic(_ra6da6e77aReturn)
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase6() bool {
	return __ractx.v0.Counter < __ractx.v1.Counter
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCaseBody7() {
	{
		__ractx.t2 = -1
		panic(_ra6da6e77aReturn)
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase8() bool {
	return __ractx.v0.Counter > __ractx.v1.Counter
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCaseBody9() {
	{
		__ractx.t2 = 1
		panic(_ra6da6e77aReturn)
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase10() bool {
	return __ractx.v0.Node < __ractx.v1.Node
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCaseBody11() {
	{
		__ractx.t2 = -1
		panic(_ra6da6e77aReturn)
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase12() bool {
	return __ractx.v0.Node > __ractx.v1.Node
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCaseBody13() {
	{
		__ractx.t2 = 1
		panic(_ra6da6e77aReturn)
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aSwitchDefault14() {
	{
		__ractx.t2 = 0
		panic(_ra6da6e77aReturn)
	}
}
