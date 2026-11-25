package filesystem

import (
	"os"
	"path/filepath"
	"reassay/hlc"
	"reassay/world"
	"testing"
)

func _ra51aaa636RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra51aaa636Loop)
	if !_ra51aaa636LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra51aaa636LoopMatches(signal _ra51aaa636Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra51aaa636All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra51aaa636Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunAtomDoesNotAppendWhenClockSaveFails(t *testing.T) {
	__ractx := &_ra6ff7c9deCtx{v0: t}
	defer func() {
		value := recover()
		_ra6ff7c9deRecoverReturn(value)
	}()
	defer func() {
		_ra6ff7c9deRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6ff7c9deCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     *world.Chain
	v4     string
	v5     *hlc.Clock
	v6     error
	v7     error
	v8     error
	v9     Reply
	v10    []world.Record
	v11    error
	v12    bool
	v13    error
	defers []func()
}

func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep1() {
	__ractx.v1, __ractx.v2, __ractx.v3 = newManager(__ractx.v0, nil)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep2() {
	__ractx.v4 = filepath.Join(__ractx.v2.State(), "clock.json")
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep3() {
	__ractx.v5, __ractx.v6 = hlc.New("test", __ractx.v4)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deCond5() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep7() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deThen6() {
	__ractx._ra6ff7c9deStep7()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIf4() {
	if __ractx._ra6ff7c9deCond5() {
		__ractx._ra6ff7c9deThen6()
	}
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep8() {
	__ractx.v1.Clock = __ractx.v5
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deCond10() bool {
	return __ractx.v7 != nil && !os.IsNotExist(__ractx.v7)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIfInit11() {
	__ractx.v7 = os.Remove(__ractx.v4)
}
