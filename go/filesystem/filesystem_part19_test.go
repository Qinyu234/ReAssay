package filesystem

import "context"

func (__ractx *_ra3f29327bCtx) _ra3f29327bStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, nil)
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bStep2() {
	__ractx.v4 = __ractx.v1.Run(context.Background(), "echo a > a.txt\nfrobnicate x", "")
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bCond4() bool {
	return __ractx.v4.Err == nil
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bStep6() {
	__ractx.v0.Fatal("bad script accepted")
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bThen5() {
	__ractx._ra3f29327bStep6()
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bIf3() {
	if __ractx._ra3f29327bCond4() {
		__ractx._ra3f29327bThen5()
	}
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bCond8() bool {
	return __ractx.v5
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bIfInit9() {
	__ractx.v5, _ = __ractx.v2.ExistsFile("a.txt")
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bStep11() {
	__ractx.v0.Fatal("first line ran despite the veto")
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bThen10() {
	__ractx._ra3f29327bStep11()
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bIf7() {
	__ractx._ra3f29327bIfInit9()
	if __ractx._ra3f29327bCond8() {
		__ractx._ra3f29327bThen10()
	}
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bStep12() {
	__ractx.v6, _ = __ractx.v3.Records()
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bCond14() bool {
	return len(__ractx.v6) != 0
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bStep16() {
	__ractx.v0.Fatalf("records = %d", len(__ractx.v6))
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bThen15() {
	__ractx._ra3f29327bStep16()
}
func (__ractx *_ra3f29327bCtx) _ra3f29327bIf13() {
	if __ractx._ra3f29327bCond14() {
		__ractx._ra3f29327bThen15()
	}
}
func (__ractx *_ra3f29327bCtx) execute() {
	__ractx._ra3f29327bStep1()
	__ractx._ra3f29327bStep2()
	__ractx._ra3f29327bIf3()
	__ractx._ra3f29327bIf7()
	__ractx._ra3f29327bStep12()
	__ractx._ra3f29327bIf13()
}

var _ra3f29327bReturn = &struct{}{}

type _ra3f29327bLoop struct {
	id        int
	breakLoop bool
}

func _ra3f29327bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3f29327bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3f29327bReturn {
		panic(value)
	}
}
