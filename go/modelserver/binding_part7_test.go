package modelserver_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

func (__ractx *_ra6af25edcCtx) _ra6af25edcStep63() {
	__ractx.v0.Fatalf("the replay lost configuration: %+v", __ractx.v16.Configuration)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen62() {
	__ractx._ra6af25edcStep63()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf60() {
	if __ractx._ra6af25edcCond61() {
		__ractx._ra6af25edcThen62()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond65() bool {
	return __ractx.v16.ContextDigest != __ractx.v9
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep67() {
	__ractx.v0.Fatalf("the replay lost context_digest: %q", __ractx.v16.ContextDigest)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen66() {
	__ractx._ra6af25edcStep67()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf64() {
	if __ractx._ra6af25edcCond65() {
		__ractx._ra6af25edcThen66()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond69() bool {
	return __ractx.v1.last().hits != 1
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep71() {
	__ractx.v0.Fatalf("a replay should not hit the vendor again: hits=%d", __ractx.v1.last().hits)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen70() {
	__ractx._ra6af25edcStep71()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf68() {
	if __ractx._ra6af25edcCond69() {
		__ractx._ra6af25edcThen70()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep72() {
	__ractx.v18, __ractx.v19 = os.ReadFile(filepath.Join(__ractx.v7.Root(), "usage.jsonl"))
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond74() bool {
	return __ractx.v19 != nil
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep76() {
	__ractx.v0.Fatalf("read ledger: %v", __ractx.v19)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen75() {
	__ractx._ra6af25edcStep76()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf73() {
	if __ractx._ra6af25edcCond74() {
		__ractx._ra6af25edcThen75()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond78() bool {
	return __ractx.v21 != nil
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIfInit79() {
	__ractx.v21 = json.Unmarshal([]byte(strings.TrimSpace(string(__ractx.v18))), &__ractx.v20)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep81() {
	__ractx.v0.Fatalf("cannot decode the ledger entry: %v", __ractx.v21)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen80() {
	__ractx._ra6af25edcStep81()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf77() {
	__ractx._ra6af25edcIfInit79()
	if __ractx._ra6af25edcCond78() {
		__ractx._ra6af25edcThen80()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond83() bool {
	return _raAny(func() bool {
		return __ractx.v20.Configuration != __ractx.v4
	}, func() bool {
		return __ractx.v20.ConfigurationRevision != __ractx.v5.Revision
	}, func() bool {
		return __ractx.v20.ConfigurationDigest != __ractx.v6
	}, func() bool {
		return __ractx.v20.ContextDigest != __ractx.v9
	})
}
