package cases

import (
	"fmt"
	"os"
	"path/filepath"
)

func _ra608bed2dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra608bed2dLoop)
	if !_ra608bed2dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra608bed2dLoopMatches(signal _ra608bed2dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra608bed2dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra608bed2dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func Discover(root string) (result1 []string, result2 error) {
	__ractx := &_ra3315f158Ctx{v0: root}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra3315f158RecoverReturn(value)
	}()
	defer func() {
		_ra3315f158RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3315f158Ctx struct {
	v0     string
	t1     []string
	t2     error
	v3     []os.DirEntry
	v4     error
	v5     []string
	v6     os.DirEntry
	v7     string
	v8     error
	defers []func()
	t10    []os.DirEntry
}

func (__ractx *_ra3315f158Ctx) _ra3315f158Step1() {
	__ractx.v3, __ractx.v4 = os.ReadDir(__ractx.v0)
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("read case root: %w", __ractx.v4)
		panic(_ra3315f158Return)
	}
}
func (__ractx *_ra3315f158Ctx) _ra3315f158If2() {
	if __ractx._ra3315f158Cond3() {
		__ractx._ra3315f158Then4()
	}
}
func (__ractx *_ra3315f158Ctx) _ra3315f158RangeValue6() {
	__ractx.t10 = __ractx.v3
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Cond9() bool {
	return !__ractx.v6.IsDir()
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Then10() {
	panic(_ra3315f158Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra3315f158Ctx) _ra3315f158If8() {
	if __ractx._ra3315f158Cond9() {
		__ractx._ra3315f158Then10()
	}
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Step11() {
	__ractx.v7 = filepath.Join(__ractx.v0, __ractx.v6.Name())
}
func (__ractx *_ra3315f158Ctx) _ra3315f158Cond13() bool {
	return __ractx.v8 == nil
}
