package world

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDigestInputCoversEveryRecordField(t *testing.T) {
	__ractx := &_ra1a2ab21eCtx{v0: t}
	defer func() {
		value := recover()
		_ra1a2ab21eRecoverReturn(value)
	}()
	defer func() {
		_ra1a2ab21eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1a2ab21eCtx struct {
	v0     *testing.T
	v1     Record
	v2     []byte
	v3     error
	v4     []byte
	v5     map[string]bool
	v6     map[string]bool
	v7     string
	defers []func()
	t9     map[string]bool
}

func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eStep1() {
	__ractx.v1 = Record{Seq: 7, At: time.Date(2026, 11, 21, 4,
		0, 0, 0, time.UTC), Cmd: "echo hi > a.txt",
		Pairs: []Pair{{Forward: Op{Kind: KindRedirect, Path: "a.txt",
			Content: []byte("hi\n")}}}, Group: "g1", Stage: 2, Call: "call_1",
		Kind: KindUndo, Actor: "model", Owner: "run_7",
		Stamp: "0000019000000000-0000000001-node", Prev: strings.Repeat("a",
			64), Hash: strings.Repeat("b", 64), TraceID: "4bf92f3577b34da6a3ce929d0e0e4736", SpanID: "00f067aa0ba902b7"}
	__ractx.v2, __ractx.v3 = json.Marshal(__ractx.v1)
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eThen4() {
	__ractx._ra1a2ab21eStep5()
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eIf2() {
	if __ractx._ra1a2ab21eCond3() {
		__ractx._ra1a2ab21eThen4()
	}
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eStep6() {
	__ractx.v4, __ractx.v3 = json.Marshal(recordDigestInput{Seq: __ractx.v1.Seq,
		At: __ractx.v1.At, Cmd: __ractx.v1.Cmd, Pairs: __ractx.v1.Pairs,
		Group: __ractx.v1.Group, Stage: __ractx.v1.Stage,
		Call: __ractx.v1.Call, Kind: __ractx.v1.Kind, Actor: __ractx.v1.Actor,
		Owner: __ractx.v1.Owner, Stamp: __ractx.v1.Stamp,
		Prev: __ractx.v1.Prev, TraceID: __ractx.v1.TraceID, SpanID: __ractx.v1.SpanID})
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eStep10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eThen9() {
	__ractx._ra1a2ab21eStep10()
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eIf7() {
	if __ractx._ra1a2ab21eCond8() {
		__ractx._ra1a2ab21eThen9()
	}
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eStep11() {
	__ractx.v5 = jsonKeys(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eStep12() {
	__ractx.v6 = jsonKeys(__ractx.v0, __ractx.v4)
}
func (__ractx *_ra1a2ab21eCtx) _ra1a2ab21eStep13() {
	delete(__ractx.v5, "hash")
}
