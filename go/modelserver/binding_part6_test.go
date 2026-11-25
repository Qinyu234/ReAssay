package modelserver_test

import (
	"encoding/json"
	"net/http"
)

func (__ractx *_ra6af25edcCtx) _ra6af25edcStep41() {
	__ractx.v0.Fatalf("vendor received temperature = %v, want 0.7", __ractx.v15.temperature)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen40() {
	__ractx._ra6af25edcStep41()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf38() {
	if __ractx._ra6af25edcCond39() {
		__ractx._ra6af25edcThen40()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond43() bool {
	return len(__ractx.v15.tools) != 1 || __ractx.v15.tools[0] != "bash"
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep45() {
	__ractx.v0.Fatalf("vendor received tools = %v, want [bash]", __ractx.v15.tools)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen44() {
	__ractx._ra6af25edcStep45()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf42() {
	if __ractx._ra6af25edcCond43() {
		__ractx._ra6af25edcThen44()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep46() {
	__ractx.v11, __ractx.v12 = postJSON(__ractx.v0, __ractx.v8, __ractx.v7.Token(), "/v1/chat", __ractx.v10)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond48() bool {
	return __ractx.v11.StatusCode != http.StatusOK
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep50() {
	__ractx.v0.Fatalf("replay status code %d: %s", __ractx.v11.StatusCode, __ractx.v12)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen49() {
	__ractx._ra6af25edcStep50()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf47() {
	if __ractx._ra6af25edcCond48() {
		__ractx._ra6af25edcThen49()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond52() bool {
	return __ractx.v17 != nil
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIfInit53() {
	__ractx.v17 = json.Unmarshal(__ractx.v12, &__ractx.v16)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep55() {
	__ractx.v0.Fatalf("cannot decode the replay: %v", __ractx.v17)
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen54() {
	__ractx._ra6af25edcStep55()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf51() {
	__ractx._ra6af25edcIfInit53()
	if __ractx._ra6af25edcCond52() {
		__ractx._ra6af25edcThen54()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond57() bool {
	return !__ractx.v16.Replayed
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcStep59() {
	__ractx.v0.Fatal("the second identical request should be marked as a replay")
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcThen58() {
	__ractx._ra6af25edcStep59()
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcIf56() {
	if __ractx._ra6af25edcCond57() {
		__ractx._ra6af25edcThen58()
	}
}
func (__ractx *_ra6af25edcCtx) _ra6af25edcCond61() bool {
	return _raAny(func() bool {
		return __ractx.v16.Configuration == nil
	}, func() bool {
		return __ractx.v16.Configuration.ID !=
			__ractx.v4
	}, func() bool {
		return __ractx.v16.Configuration.Revision !=
			__ractx.v5.Revision
	}, func() bool {
		return __ractx.v16.Configuration.Digest != __ractx.v6
	})
}
