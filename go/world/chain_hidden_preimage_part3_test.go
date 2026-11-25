package world

import "os"

func (__ractx *_ra4edad71eCtx) _ra4edad71eIf37() {
	if __ractx._ra4edad71eCond38() {
		__ractx._ra4edad71eThen39()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eElse36() {
	__ractx._ra4edad71eIf37()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond42() bool {
	return __ractx.v10
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIfInit43() {
	__ractx.v10, _ = __ractx.v1.ExistsFile("a.txt")
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep45() {
	__ractx.v0.Fatal("rm_undo wrote the discarded bytes back into the world")
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen44() {
	__ractx._ra4edad71eStep45()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf41() {
	__ractx._ra4edad71eIfInit43()
	if __ractx._ra4edad71eCond42() {
		__ractx._ra4edad71eThen44()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep46() {
	__ractx.v11, __ractx.v3 = os.ReadFile(__ractx.v7)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond48() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep50() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen49() {
	__ractx._ra4edad71eStep50()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf47() {
	if __ractx._ra4edad71eCond48() {
		__ractx._ra4edad71eThen49()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond52() bool {
	return string(__ractx.v11) != "attacker-bytes\n"
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep54() {
	__ractx.v0.Fatalf("hidden bytes changed: %q", __ractx.v11)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen53() {
	__ractx._ra4edad71eStep54()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf51() {
	if __ractx._ra4edad71eCond52() {
		__ractx._ra4edad71eThen53()
	}
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eCond56() bool {
	return __ractx.v13 != nil || len(__ractx.v12) != 1
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIfInit57() {
	__ractx.v12, __ractx.v13 = __ractx.v2.Records()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eStep59() {
	__ractx.v0.Fatalf("chain should still have 1 record: %d, %v", len(__ractx.v12), __ractx.v13)
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eThen58() {
	__ractx._ra4edad71eStep59()
}
func (__ractx *_ra4edad71eCtx) _ra4edad71eIf55() {
	__ractx._ra4edad71eIfInit57()
	if __ractx._ra4edad71eCond56() {
		__ractx._ra4edad71eThen58()
	}
}
