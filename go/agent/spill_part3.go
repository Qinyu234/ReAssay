package agent

import (
	"os"
	"path/filepath"
)

func (__ractx *_ra85a7e17Ctx) _ra85a7e17IfInit3() {
	__ractx.v2, __ractx.v3 = os.UserCacheDir()
}
func (__ractx *_ra85a7e17Ctx) _ra85a7e17Step5() {
	__ractx.v1 = append(__ractx.v1, filepath.Join(__ractx.v2, "reassay", "spill"))
}
func (__ractx *_ra85a7e17Ctx) _ra85a7e17Then4() {
	__ractx._ra85a7e17Step5()
}
func (__ractx *_ra85a7e17Ctx) _ra85a7e17If1() {
	__ractx._ra85a7e17IfInit3()
	if __ractx._ra85a7e17Cond2() {
		__ractx._ra85a7e17Then4()
	}
}
func (__ractx *_ra85a7e17Ctx) _ra85a7e17Step6() {
	__ractx.v1 = append(__ractx.v1, filepath.Join(os.TempDir(), "reassay-spill"))
}
func (__ractx *_ra85a7e17Ctx) _ra85a7e17Cond8() bool {
	return __ractx.v5 == nil
}
func (__ractx *_ra85a7e17Ctx) _ra85a7e17IfInit9() {
	__ractx.v4, __ractx.v5 = os.Getwd()
}
func (__ractx *_ra85a7e17Ctx) _ra85a7e17Step11() {
	__ractx.v1 = append(__ractx.v1, filepath.Join(__ractx.v4, ".reassay", "spill"))
}
func (__ractx *_ra85a7e17Ctx) _ra85a7e17Then10() {
	__ractx._ra85a7e17Step11()
}
func (__ractx *_ra85a7e17Ctx) _ra85a7e17If7() {
	__ractx._ra85a7e17IfInit9()
	if __ractx._ra85a7e17Cond8() {
		__ractx._ra85a7e17Then10()
	}
}
func (__ractx *_ra85a7e17Ctx) execute() {
	{
		__ractx.v1 = *new([]string)
	}
	__ractx._ra85a7e17If1()
	__ractx._ra85a7e17Step6()
	__ractx._ra85a7e17If7()
	{
		__ractx.t0 = __ractx.v1
		panic(_ra85a7e17Return)
	}
}

var _ra85a7e17Return = &struct{}{}

type _ra85a7e17Loop struct {
	id        int
	breakLoop bool
}

func _ra85a7e17RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra85a7e17RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra85a7e17Return {
		panic(value)
	}
}
func _ra85a7e17RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra85a7e17RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra85a7e17RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra85a7e17Loop)
	if !_ra85a7e17LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra85a7e17LoopMatches(signal _ra85a7e17Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
