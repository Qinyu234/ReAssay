package world

import (
	"sync"
	"testing"
)

func TestUndoGroupNeverUndoesANewerGroup(t *testing.T) {
	__ractx := &_rae1ec51fCtx{v0: t}
	defer func() {
		value := recover()
		_rae1ec51fRecoverReturn(value)
	}()
	defer func() {
		_rae1ec51fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae1ec51fCtx struct {
	v0     *testing.T
	v1     int
	v2     *World
	v3     *Chain
	v4     error
	v5     Pair
	v6     chan struct{}
	v7     sync.WaitGroup
	v8     int
	v9     error
	v10    []Record
	v11    int
	defers []func()
}

func (__ractx *_rae1ec51fCtx) _rae1ec51fInit2() {
	__ractx.v1 = 0
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fCond3() bool {
	return __ractx.v1 < 20
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep5() {
	__ractx.v2 = tempWorld(__ractx.v0)
	__ractx.v3, __ractx.v4 = OpenChain(__ractx.v2.State())
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fCond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep9() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fThen8() {
	__ractx._rae1ec51fStep9()
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fIf6() {
	if __ractx._rae1ec51fCond7() {
		__ractx._rae1ec51fThen8()
	}
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep10() {
	appendWrite(__ractx.v0, __ractx.v2, __ractx.v3, "a.txt", "a", "gA")
	appendWrite(__ractx.v0, __ractx.v2, __ractx.v3, "b.txt", "b", "gB")
	__ractx.v5 = Pair{Forward: Op{Kind: KindRedirect, Path: "c.txt",
		Content: []byte("c")}, Inverse: Op{Kind: KindUnlink, Path: "c.txt"}}
	__ractx.v6 = make(chan struct{})
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep11() {
	__ractx.v7.Add(2)
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep12() {
	go func() {
		defer __ractx.v7.Done()
		<-__ractx.v6
		__ractx.v8, __ractx.v9 = __ractx.v3.UndoGroup(__ractx.v2, "gA")
	}()
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep13() {
	go func() {
		defer __ractx.v7.Done()
		<-__ractx.v6
		_, _ = __ractx.v3.AppendAtom("newer", "", "gC", 1, []Pair{__ractx.v5})
	}()
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fStep14() {
	close(__ractx.v6)
	__ractx.v7.Wait()
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fCond16() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rae1ec51fCtx) _rae1ec51fThen17() {
	panic(_rae1ec51fLoop{id: 1, breakLoop: false})
}
