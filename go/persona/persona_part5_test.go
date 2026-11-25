package persona

func (__ractx *_ra9335b1afCtx) _ra9335b1afStep1() {
	__ractx.v1, _ = openCatalog(__ractx.v0)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep2() {
	__ractx.v2, __ractx.v3 = __ractx.v1.PublishSkill(testSkill("custom"), 0)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afCond4() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep6() {
	__ractx.v0.Fatalf("create skill: %v", __ractx.v3)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afThen5() {
	__ractx._ra9335b1afStep6()
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIf3() {
	if __ractx._ra9335b1afCond4() {
		__ractx._ra9335b1afThen5()
	}
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afCond8() bool {
	return __ractx.v2.Revision != 1
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep10() {
	__ractx.v0.Fatalf("new skill revision = %d", __ractx.v2.Revision)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afThen9() {
	__ractx._ra9335b1afStep10()
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIf7() {
	if __ractx._ra9335b1afCond8() {
		__ractx._ra9335b1afThen9()
	}
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep11() {
	__ractx.v4 = testSkill("custom")
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep12() {
	__ractx.v4.Instructions = "new instructions."
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep13() {
	__ractx.v5, __ractx.v3 = __ractx.v1.PublishSkill(__ractx.v4, 1)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afCond15() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep17() {
	__ractx.v0.Fatalf("update skill: %v", __ractx.v3)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afThen16() {
	__ractx._ra9335b1afStep17()
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIf14() {
	if __ractx._ra9335b1afCond15() {
		__ractx._ra9335b1afThen16()
	}
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afCond19() bool {
	return __ractx.v5.Revision != 2
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep21() {
	__ractx.v0.Fatalf("revision after update = %d", __ractx.v5.Revision)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afThen20() {
	__ractx._ra9335b1afStep21()
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIf18() {
	if __ractx._ra9335b1afCond19() {
		__ractx._ra9335b1afThen20()
	}
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep22() {
	__ractx.v6, __ractx.v3 = __ractx.v1.Skill("custom", 1)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afCond24() bool {
	return __ractx.v3 != nil
}
