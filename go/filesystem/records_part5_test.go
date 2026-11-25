package filesystem

import (
	"os"
	"path/filepath"
)

func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deCond34() bool {
	return !os.IsNotExist(__ractx.v11)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIfInit35() {
	_, __ractx.v11 = os.Stat(filepath.Join(__ractx.v2.Root(), "a.txt"))
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep37() {
	__ractx.v0.Fatalf("a.txt still exists after the clock failure: %v", __ractx.v11)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deThen36() {
	__ractx._ra6ff7c9deStep37()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIf33() {
	__ractx._ra6ff7c9deIfInit35()
	if __ractx._ra6ff7c9deCond34() {
		__ractx._ra6ff7c9deThen36()
	}
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deCond39() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIfInit40() {
	_, __ractx.v12, __ractx.v13 = __ractx.v3.Interrupted()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep42() {
	__ractx.v0.Fatal(__ractx.v13)
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deThen41() {
	__ractx._ra6ff7c9deStep42()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIf38() {
	__ractx._ra6ff7c9deIfInit40()
	if __ractx._ra6ff7c9deCond39() {
		__ractx._ra6ff7c9deThen41()
		return
	} else {
		__ractx._ra6ff7c9deElse43()
	}
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deCond45() bool {
	return __ractx.v12
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deStep47() {
	__ractx.v0.Fatal("pending.json remained after the clock failure and rollback")
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deThen46() {
	__ractx._ra6ff7c9deStep47()
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deIf44() {
	if __ractx._ra6ff7c9deCond45() {
		__ractx._ra6ff7c9deThen46()
	}
}
func (__ractx *_ra6ff7c9deCtx) _ra6ff7c9deElse43() {
	__ractx._ra6ff7c9deIf44()
}
func (__ractx *_ra6ff7c9deCtx) execute() {
	__ractx._ra6ff7c9deStep1()
	__ractx._ra6ff7c9deStep2()
	__ractx._ra6ff7c9deStep3()
	__ractx._ra6ff7c9deIf4()
	__ractx._ra6ff7c9deStep8()
	__ractx._ra6ff7c9deIf9()
	__ractx._ra6ff7c9deIf14()
	__ractx._ra6ff7c9deStep19()
	__ractx._ra6ff7c9deIf20()
	__ractx._ra6ff7c9deStep24()
	__ractx._ra6ff7c9deIf25()
	__ractx._ra6ff7c9deIf29()
	__ractx._ra6ff7c9deIf33()
	__ractx._ra6ff7c9deIf38()
}

var _ra6ff7c9deReturn = &struct{}{}

type _ra6ff7c9deLoop struct {
	id        int
	breakLoop bool
}

func _ra6ff7c9deRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
