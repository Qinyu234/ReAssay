package kernel

import "reassay/world"

func (__ractx *_raa88aa1deCtx) _raa88aa1deIfInit19() {
	__ractx.v5, __ractx.v6 = __ractx.v1.World().ExistsFile("A.TXT")
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deStep21() {
	__ractx.v0.Fatalf("new name is not visible: %v, %v", __ractx.v5, __ractx.v6)
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deThen20() {
	__ractx._raa88aa1deStep21()
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deIf17() {
	__ractx._raa88aa1deIfInit19()
	if __ractx._raa88aa1deCond18() {
		__ractx._raa88aa1deThen20()
	}
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deStep22() {
	__ractx.v7, __ractx.v8 = __ractx.v1.Chain().Records()
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deCond24() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deStep26() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deThen25() {
	__ractx._raa88aa1deStep26()
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deIf23() {
	if __ractx._raa88aa1deCond24() {
		__ractx._raa88aa1deThen25()
	}
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deCond28() bool {
	return len(__ractx.v7) != 1
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deStep30() {
	__ractx.v0.Fatalf("%d records on the chain, want 1", len(__ractx.v7))
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deThen29() {
	__ractx._raa88aa1deStep30()
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deIf27() {
	if __ractx._raa88aa1deCond28() {
		__ractx._raa88aa1deThen29()
	}
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deStep31() {
	__ractx.v9 = __ractx.v7[0].Pairs[0]
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deCond33() bool {
	return _raAny(func() bool {
		return __ractx.v9.Forward.Kind != world.KindMv
	}, func() bool {
		return __ractx.v9.Forward.Src != "a.txt"
	}, func() bool {
		return __ractx.v9.Forward.Dst != "A.TXT"
	})
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deStep35() {
	__ractx.v0.Fatalf("forward op is not a case-only mv: %+v", __ractx.v9.Forward)
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deThen34() {
	__ractx._raa88aa1deStep35()
}
func (__ractx *_raa88aa1deCtx) _raa88aa1deIf32() {
	if __ractx._raa88aa1deCond33() {
		__ractx._raa88aa1deThen34()
	}
}
func (__ractx *_raa88aa1deCtx) execute() {
	__ractx._raa88aa1deStep1()
	__ractx._raa88aa1deIf2()
	__ractx._raa88aa1deIf7()
	__ractx._raa88aa1deIf12()
	__ractx._raa88aa1deIf17()
	__ractx._raa88aa1deStep22()
	__ractx._raa88aa1deIf23()
	__ractx._raa88aa1deIf27()
	__ractx._raa88aa1deStep31()
	__ractx._raa88aa1deIf32()
}

var _raa88aa1deReturn = &struct{}{}

type _raa88aa1deLoop struct {
	id        int
	breakLoop bool
}
