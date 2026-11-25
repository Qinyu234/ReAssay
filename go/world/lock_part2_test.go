package world

import (
	"fmt"
	"os"
	"testing"
	"time"
)

func (__ractx *_ra60095d2cCtx) _ra60095d2cThen18() {
	__ractx._ra60095d2cStep19()
}
func (__ractx *_ra60095d2cCtx) _ra60095d2cIf16() {
	if __ractx._ra60095d2cCond17() {
		__ractx._ra60095d2cThen18()
	}
}
func (__ractx *_ra60095d2cCtx) execute() {
	__ractx._ra60095d2cIf1()
	__ractx._ra60095d2cStep5()
	__ractx._ra60095d2cIf6()
	{
		deferFn := __ractx.v2.release
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra60095d2cStep11()
	__ractx._ra60095d2cIf12()
	__ractx._ra60095d2cIf16()
}

var _ra60095d2cReturn = &struct{}{}

type _ra60095d2cLoop struct {
	id        int
	breakLoop bool
}

func _ra60095d2cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra60095d2cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra60095d2cReturn {
		panic(value)
	}
}
func _ra60095d2cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra60095d2cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra60095d2cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra60095d2cLoop)
	if !_ra60095d2cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra60095d2cLoopMatches(signal _ra60095d2cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra60095d2cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra60095d2cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestLockHelper(t *testing.T) {
	if os.Getenv("WORLD_LOCK_HELPER") == "" {
		t.Skip("only runs in the subprocess started by TestLockIsHeldAcrossProcesses")
	}
	other := newFileLock(os.Getenv("WORLD_LOCK_PATH"))
	if err := other.acquire(300 * time.Millisecond); err != nil {
		fmt.Println("LOCKED:", err)
		return
	}
	other.release()
	t.Fatal("child should not acquire the lock while the parent holds it")
}
