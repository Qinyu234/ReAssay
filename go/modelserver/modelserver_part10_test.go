package modelserver_test

import (
	"os"
	"path/filepath"
	"strings"
)

func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond21() bool {
	return __ractx.v6.Usage.Reasoning != 2
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep23() {
	__ractx.v0.Fatalf("reasoning tokens were not passed through: %+v", __ractx.v6.Usage)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen22() {
	__ractx._ra5ec2e9ebStep23()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf20() {
	if __ractx._ra5ec2e9ebCond21() {
		__ractx._ra5ec2e9ebThen22()
	}
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond25() bool {
	return __ractx.v6.Replayed
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep27() {
	__ractx.v0.Fatal("the first call should not be marked as a replay")
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen26() {
	__ractx._ra5ec2e9ebStep27()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf24() {
	if __ractx._ra5ec2e9ebCond25() {
		__ractx._ra5ec2e9ebThen26()
	}
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond29() bool {
	return __ractx.v2.Hits() != 1
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep31() {
	__ractx.v0.Fatalf("vendor received %d requests, want 1", __ractx.v2.Hits())
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen30() {
	__ractx._ra5ec2e9ebStep31()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf28() {
	if __ractx._ra5ec2e9ebCond29() {
		__ractx._ra5ec2e9ebThen30()
	}
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep32() {
	__ractx.v5, __ractx.v8 = os.ReadFile(filepath.Join(__ractx.v1.Root(), "usage.jsonl"))
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond34() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep36() {
	__ractx.v0.Fatalf("read ledger: %v", __ractx.v8)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen35() {
	__ractx._ra5ec2e9ebStep36()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf33() {
	if __ractx._ra5ec2e9ebCond34() {
		__ractx._ra5ec2e9ebThen35()
	}
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep37() {
	__ractx.v9 = strings.Split(strings.TrimSpace(string(__ractx.v5)), "\n")
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebCond39() bool {
	return len(__ractx.v9) != 1
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebStep41() {
	__ractx.v0.Fatalf("ledger has %d lines, want 1: %s", len(__ractx.v9), __ractx.v5)
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebThen40() {
	__ractx._ra5ec2e9ebStep41()
}
func (__ractx *_ra5ec2e9ebCtx) _ra5ec2e9ebIf38() {
	if __ractx._ra5ec2e9ebCond39() {
		__ractx._ra5ec2e9ebThen40()
	}
}
