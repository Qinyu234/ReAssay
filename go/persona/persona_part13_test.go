package persona

import "encoding/hex"

func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then55() {
	__ractx._ra983c2bb6Step56()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If53() {
	if __ractx._ra983c2bb6Cond54() {
		__ractx._ra983c2bb6Then55()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond58() bool {
	return __ractx.v13 != nil
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6IfInit59() {
	_, __ractx.v13 = hex.DecodeString(__ractx.v8.Digest)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step61() {
	__ractx.v0.Fatalf("digest is not hexadecimal: %v", __ractx.v13)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then60() {
	__ractx._ra983c2bb6Step61()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If57() {
	__ractx._ra983c2bb6IfInit59()
	if __ractx._ra983c2bb6Cond58() {
		__ractx._ra983c2bb6Then60()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step62() {
	__ractx.v14, __ractx.v9 = __ractx.v1.Resolve("custom", 1, []SkillRef{{ID: "beta"}, {ID: "alpha"}})
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond64() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step66() {
	__ractx.v0.Fatalf("second resolve: %v", __ractx.v9)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then65() {
	__ractx._ra983c2bb6Step66()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If63() {
	if __ractx._ra983c2bb6Cond64() {
		__ractx._ra983c2bb6Then65()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond68() bool {
	return __ractx.v14.Digest != __ractx.v8.Digest
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step70() {
	__ractx.v0.Fatalf("the same resolution should yield the same digest: %s vs %s", __ractx.v14.Digest, __ractx.v8.Digest)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then69() {
	__ractx._ra983c2bb6Step70()
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6If67() {
	if __ractx._ra983c2bb6Cond68() {
		__ractx._ra983c2bb6Then69()
	}
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step71() {
	__ractx.v15 = __ractx.v6
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step72() {
	__ractx.v15.Prompt = "edited hint"
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Cond74() bool {
	return __ractx.v16 != nil
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6IfInit75() {
	_, __ractx.v16 = __ractx.v1.PublishPersona(__ractx.v15, 1)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Step77() {
	__ractx.v0.Fatalf("update persona: %v", __ractx.v16)
}
func (__ractx *_ra983c2bb6Ctx) _ra983c2bb6Then76() {
	__ractx._ra983c2bb6Step77()
}
