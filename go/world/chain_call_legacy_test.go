package world

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestEmptyCallKeepsLegacyBytes(t *testing.T) {
	__ractx := &_ra2f6bd25Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2f6bd25RecoverReturn(value)
	}()
	defer func() {
		_ra2f6bd25RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2f6bd25Ctx struct {
	v0     *testing.T
	v1     Record
	v2     []byte
	v3     error
	v4     string
	v5     []byte
	v6     string
	v7     *World
	v8     *Chain
	v9     error
	v10    []string
	defers []func()
}

func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step1() {
	__ractx.v1 = Record{Seq: 1, At: time.Date(2026, 11, 21, 4,
		0, 0, 0, time.UTC), Cmd: "echo hi", Group: "g1", Stage: 1, Hash: strings.Repeat("a", 64)}
	__ractx.v2, __ractx.v3 = json.Marshal(__ractx.v1)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Then4() {
	__ractx._ra2f6bd25Step5()
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25If2() {
	if __ractx._ra2f6bd25Cond3() {
		__ractx._ra2f6bd25Then4()
	}
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step6() {
	__ractx.v4 = "{\"seq\":1,\"at\":\"2026-11-21T04:00:00Z\",\"cmd\":\"echo hi\",\"pairs\"" +
		":null,\"group\":\"g1\",\"stage\":1,\"hash\":\"" + strings.Repeat("a", 64) + `"}`
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Cond8() bool {
	return string(__ractx.v2) != __ractx.v4
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step10() {
	__ractx.v0.Fatalf("record bytes with empty call changed:\n got %s\nwant %s", __ractx.v2, __ractx.v4)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Then9() {
	__ractx._ra2f6bd25Step10()
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25If7() {
	if __ractx._ra2f6bd25Cond8() {
		__ractx._ra2f6bd25Then9()
	}
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Cond12() bool {
	return bytes.Contains(__ractx.v2, []byte(`"call"`))
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step14() {
	__ractx.v0.Fatalf("record with empty call should not contain the call key: %s", __ractx.v2)
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Then13() {
	__ractx._ra2f6bd25Step14()
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25If11() {
	if __ractx._ra2f6bd25Cond12() {
		__ractx._ra2f6bd25Then13()
	}
}
func (__ractx *_ra2f6bd25Ctx) _ra2f6bd25Step15() {
	__ractx.v5, __ractx.v3 = json.Marshal(recordDigestInput{Seq: __ractx.v1.Seq,
		At: __ractx.v1.At, Cmd: __ractx.v1.Cmd, Pairs: __ractx.v1.Pairs, Group: __ractx.v1.Group, Stage: __ractx.v1.Stage})
}
