package gate

import (
	"os"
	"path/filepath"
	"reassay/world"
	"strings"
	"testing"
)

func Test02NoStaleServiceNames(t *testing.T) {
	root := repoRoot(t)
	gateDir := filepath.Join(root, "go", "gate") + string(os.PathSeparator)
	walkRepo(t, root, func(path string) {
		(&reassayLitd4d6e6fdCapture{v0: t, v1: root, v2: gateDir, v3: path}).reassayLitd4d6e6fd(path)
	},
	)
}
func Test03InstructionVocabularyCount(t *testing.T) {
	__ractx := &_raac6c4906Ctx{v0: t}
	defer func() {
		value := recover()
		_raac6c4906RecoverReturn(value)
	}()
	defer func() {
		_raac6c4906RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raac6c4906Ctx struct {
	v0     *testing.T
	v1     []world.Kind
	v2     int
	v3     int
	v4     int
	v5     world.Kind
	defers []func()
	t7     []world.Kind
}

func (__ractx *_raac6c4906Ctx) _raac6c4906Step1() {
	__ractx.v1 = world.Kinds()
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Step2() {
	__ractx.v2, __ractx.v3, __ractx.v4 = len(__ractx.v1), 0, 0
}
func (__ractx *_raac6c4906Ctx) _raac6c4906RangeValue4() {
	__ractx.t7 = __ractx.v1
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Case7() bool {
	return strings.HasPrefix(string(__ractx.v5), "fs.")
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Step9() {
	__ractx.v3++
}
func (__ractx *_raac6c4906Ctx) _raac6c4906CaseBody8() {
	__ractx._raac6c4906Step9()
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Case10() bool {
	return strings.HasPrefix(string(__ractx.v5), "ext.")
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Step12() {
	__ractx.v4++
}
func (__ractx *_raac6c4906Ctx) _raac6c4906CaseBody11() {
	__ractx._raac6c4906Step12()
}
func (__ractx *_raac6c4906Ctx) _raac6c4906SwitchEnd13() {
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Case14() {
	if __ractx._raac6c4906Case10() {
		__ractx._raac6c4906CaseBody11()
		return
	} else {
		__ractx._raac6c4906SwitchEnd13()
	}
}
func (__ractx *_raac6c4906Ctx) _raac6c4906Case15() {
	if __ractx._raac6c4906Case7() {
		__ractx._raac6c4906CaseBody8()
		return
	} else {
		__ractx._raac6c4906Case14()
	}
}
