package kernel

import "reassay/hlc"

func (__ractx *_ra336a92aaCtx) _ra336a92aaStep20() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaThen19() {
	__ractx._ra336a92aaStep20()
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaIf17() {
	if __ractx._ra336a92aaCond18() {
		__ractx._ra336a92aaThen19()
	}
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaStep21() {
	__ractx.v7 = func(stamp string) string {
		s, err := hlc.ParseStamp(stamp)
		if err != nil {
			__ractx.v0.Fatal(err)
		}
		return s.Node
	}
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaCond23() bool {
	return __ractx.v8 != __ractx.v9
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaIfInit24() {
	__ractx.v8, __ractx.v9 = __ractx.v7(__ractx.v6[0].Stamp), __ractx.v7(mustStamp(__ractx.v0, __ractx.v2))
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaStep26() {
	__ractx.v0.Fatalf("opening twice produced different nodes: %q vs %q", __ractx.v8, __ractx.v9)
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaThen25() {
	__ractx._ra336a92aaStep26()
}
func (__ractx *_ra336a92aaCtx) _ra336a92aaIf22() {
	__ractx._ra336a92aaIfInit24()
	if __ractx._ra336a92aaCond23() {
		__ractx._ra336a92aaThen25()
	}
}
func (__ractx *_ra336a92aaCtx) execute() {
	__ractx._ra336a92aaStep1()
	__ractx._ra336a92aaIf2()
	__ractx._ra336a92aaStep6()
	__ractx._ra336a92aaIf7()
	__ractx._ra336a92aaIf11()
	__ractx._ra336a92aaStep16()
	__ractx._ra336a92aaIf17()
	__ractx._ra336a92aaStep21()
	__ractx._ra336a92aaIf22()
}

var _ra336a92aaReturn = &struct{}{}

type _ra336a92aaLoop struct {
	id        int
	breakLoop bool
}

func _ra336a92aaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra336a92aaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra336a92aaReturn {
		panic(value)
	}
}
func _ra336a92aaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra336a92aaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra336a92aaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra336a92aaLoop)
	if !_ra336a92aaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra336a92aaLoopMatches(signal _ra336a92aaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
