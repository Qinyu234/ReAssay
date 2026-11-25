package modelserver_test

import (
	"encoding/json"
	"reassay/modelserver"
)

func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond43() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIfInit44() {
	__ractx.v11 = json.Unmarshal([]byte(__ractx.v9[0]), &__ractx.v10)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep46() {
	__ractx.v0.Fatalf("cannot decode the ledger entry: %v", __ractx.v11)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen45() {
	__ractx._ra5ec2e9ebStep46()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf42() {
	__ractx._ra5ec2e9ebIfInit44()
	if __ractx._ra5ec2e9ebCond43() {
		__ractx._ra5ec2e9ebThen45()
	}
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond48() bool {
	return _raAny(func() bool {
		return __ractx.v10.ID != "req-1"
	}, func() bool {
		return __ractx.v10.Input != 10
	}, func() bool {
		return __ractx.v10.Output != 5
	})
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep50() {
	__ractx.v0.Fatalf("ledger entry = %+v", __ractx.v10)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen49() {
	__ractx._ra5ec2e9ebStep50()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf47() {
	if __ractx._ra5ec2e9ebCond48() {
		__ractx._ra5ec2e9ebThen49()
	}
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond52() bool {
	return __ractx.v10.Reasoning != 2
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep54() {
	__ractx.v0.Fatalf("the ledger did not record reasoning tokens: %+v", __ractx.v10)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen53() {
	__ractx._ra5ec2e9ebStep54()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf51() {
	if __ractx._ra5ec2e9ebCond52() {
		__ractx._ra5ec2e9ebThen53()
	}
}
func (__ractx *_ra5ec2e9ebCtx) execute() {
	__ractx._ra5ec2e9ebStep1()
	__ractx._ra5ec2e9ebStep2()
	__ractx._ra5ec2e9ebIf3()
	{
		__ractx.v6 = *new(modelserver.ChatResponse)
	}
	__ractx._ra5ec2e9ebIf7()
	__ractx._ra5ec2e9ebIf12()
	__ractx._ra5ec2e9ebIf16()
	__ractx._ra5ec2e9ebIf20()
	__ractx._ra5ec2e9ebIf24()
	__ractx._ra5ec2e9ebIf28()
	__ractx._ra5ec2e9ebStep32()
	__ractx._ra5ec2e9ebIf33()
	__ractx._ra5ec2e9ebStep37()
	__ractx._ra5ec2e9ebIf38()
	{
		__ractx.v10 = *new(modelserver.UsageLine)
	}
	__ractx._ra5ec2e9ebIf42()
	__ractx._ra5ec2e9ebIf47()
	__ractx._ra5ec2e9ebIf51()
}

var _ra5ec2e9ebReturn = &struct{}{}

type _ra5ec2e9ebLoop struct {
	id        int
	breakLoop bool
}

func _ra5ec2e9ebRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
