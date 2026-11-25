package filesystem

import (
	"context"
	"testing"
)

func _ra70a219e4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra70a219e4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestBashGrepRecordsFileNotPattern(t *testing.T) {
	__ractx := &_ra2b8db7efCtx{v0: t}
	defer func() {
		value := recover()
		_ra2b8db7efRecoverReturn(value)
	}()
	defer func() {
		_ra2b8db7efRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2b8db7efCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     Reply
	defers []func()
}

func (__ractx *_ra2b8db7efCtx) _ra2b8db7efStep1() {
	__ractx.v1, _, _ = newManager(__ractx.v0, map[string]string{"a.txt": "foo\nbar\n"})
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efStep2() {
	__ractx.v2 = __ractx.v1.Run(context.Background(), "grep -n foo a.txt", "call-grep")
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efCond4() bool {
	return __ractx.v2.Err != nil
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efStep6() {
	__ractx.v0.Fatalf("grep: %v", __ractx.v2.Err)
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efThen5() {
	__ractx._ra2b8db7efStep6()
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efIf3() {
	if __ractx._ra2b8db7efCond4() {
		__ractx._ra2b8db7efThen5()
	}
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efCond8() bool {
	return len(__ractx.v2.Reads) != 1
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efStep10() {
	__ractx.v0.Fatalf("reads = %+v", __ractx.v2.Reads)
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efThen9() {
	__ractx._ra2b8db7efStep10()
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efIf7() {
	if __ractx._ra2b8db7efCond8() {
		__ractx._ra2b8db7efThen9()
	}
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efCond12() bool {
	return __ractx.v2.Reads[0].Path != "a.txt" || __ractx.v2.Reads[0].Via != "bash:grep"
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efStep14() {
	__ractx.v0.Fatalf("read = %+v", __ractx.v2.Reads[0])
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efThen13() {
	__ractx._ra2b8db7efStep14()
}
func (__ractx *_ra2b8db7efCtx) _ra2b8db7efIf11() {
	if __ractx._ra2b8db7efCond12() {
		__ractx._ra2b8db7efThen13()
	}
}
