package cases

import "path/filepath"

func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step16() {
	__ractx.v5 = map[string]string{"rust-wal-mvcc": LanguageRust,
		"ts-schema-compiler": LanguageTS, "go-dag-scheduler": LanguageGo,
		"python-columnar-window": LanguagePy, "java-order-book": LanguageJava}
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Cond18() bool {
	return len(__ractx.v1) != len(__ractx.v5)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step20() {
	__ractx.v0.Fatalf("expected %d fixtures, got %d", len(__ractx.v5), len(__ractx.v1))
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Then19() {
	__ractx._ra5ba70c2Step20()
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2If17() {
	if __ractx._ra5ba70c2Cond18() {
		__ractx._ra5ba70c2Then19()
	}
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2RangeValue22() {
	__ractx.t12 = __ractx.v1
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Cond25() bool {
	return __ractx.v5[__ractx.v6.ID] != __ractx.v6.Lang
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step27() {
	__ractx.v0.Errorf("unexpected fixture %s (%s)", __ractx.v6.ID, __ractx.v6.Lang)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Then26() {
	__ractx._ra5ba70c2Step27()
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2If24() {
	if __ractx._ra5ba70c2Cond25() {
		__ractx._ra5ba70c2Then26()
	}
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step28() {
	__ractx.v7 = filepath.Join(FixtureDir, __ractx.v6.ID)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Cond30() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2IfInit31() {
	__ractx.v8 = CheckFixtureFiles(__ractx.v7, __ractx.v6)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step33() {
	__ractx.v0.Error(__ractx.v8)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Then32() {
	__ractx._ra5ba70c2Step33()
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2If29() {
	__ractx._ra5ba70c2IfInit31()
	if __ractx._ra5ba70c2Cond30() {
		__ractx._ra5ba70c2Then32()
	}
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step34() {
	__ractx.v9, __ractx.v10 = sourceFileCount(__ractx.v7)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Cond36() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Step38() {
	__ractx.v0.Fatal(__ractx.v10)
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Then37() {
	__ractx._ra5ba70c2Step38()
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2If35() {
	if __ractx._ra5ba70c2Cond36() {
		__ractx._ra5ba70c2Then37()
	}
}
func (__ractx *_ra5ba70c2Ctx) _ra5ba70c2Cond40() bool {
	return __ractx.v9 < 3
}
