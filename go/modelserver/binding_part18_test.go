package modelserver_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"reassay/configuration"
	"strings"
)

func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep6() {
	__ractx.v4, __ractx.v5, __ractx.v6 = createConfiguration(__ractx.v0,
		__ractx.v3, configuration.Revision{Provider: __ractx.v1.URL(),
			Model: "config-model", Params: configuration.Params{MaxOutput: 128}})
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep7() {
	__ractx.v7, __ractx.v8 = newBindingServer(__ractx.v0, __ractx.v1, __ractx.v2)
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep8() {
	__ractx.v9 = strings.Repeat("cd", 32)
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep9() {
	__ractx.v10, __ractx.v11 = postJSON(__ractx.v0, __ractx.v8,
		__ractx.v7.Token(), "/v1/chat", map[string]any{"id": "req-failed-binding",
			"configuration": map[string]any{"id": __ractx.v4,
				"revision": __ractx.v5.Revision, "digest": __ractx.v6},
			"context_digest": __ractx.v9, "messages": []any{map[string]any{"role": "user", "text": "hello"}}})
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcCond11() bool {
	return __ractx.v10.StatusCode != http.StatusBadGateway
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep13() {
	__ractx.v0.Fatalf("status code %d, want 502: %s", __ractx.v10.StatusCode, __ractx.v11)
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcThen12() {
	__ractx._ra8b0cbafcStep13()
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcIf10() {
	if __ractx._ra8b0cbafcCond11() {
		__ractx._ra8b0cbafcThen12()
	}
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep14() {
	__ractx.v12, __ractx.v13 = os.ReadFile(filepath.Join(__ractx.v7.Root(), "usage.jsonl"))
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcCond16() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep18() {
	__ractx.v0.Fatalf("read ledger: %v", __ractx.v13)
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcThen17() {
	__ractx._ra8b0cbafcStep18()
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcIf15() {
	if __ractx._ra8b0cbafcCond16() {
		__ractx._ra8b0cbafcThen17()
	}
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcCond20() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcIfInit21() {
	__ractx.v15 = json.Unmarshal([]byte(strings.TrimSpace(string(__ractx.v12))), &__ractx.v14)
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep23() {
	__ractx.v0.Fatalf("cannot decode the ledger entry: %v", __ractx.v15)
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcThen22() {
	__ractx._ra8b0cbafcStep23()
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcIf19() {
	__ractx._ra8b0cbafcIfInit21()
	if __ractx._ra8b0cbafcCond20() {
		__ractx._ra8b0cbafcThen22()
	}
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcCond25() bool {
	return __ractx.v14.Error == ""
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcStep27() {
	__ractx.v0.Fatal("the failure row did not record an error")
}
func (__ractx *_ra8b0cbafcCtx) _ra8b0cbafcThen26() {
	__ractx._ra8b0cbafcStep27()
}
