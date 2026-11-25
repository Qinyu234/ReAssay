package world

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

func (__ractx *_ra213d151Ctx) _ra213d151Cond2() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra213d151Ctx) _ra213d151IfInit3() {
	__ractx.v4 = os.MkdirAll(__ractx.v0.State(), 0o755)
}
func (__ractx *_ra213d151Ctx) _ra213d151Then4() {
	{
		__ractx.t2, __ractx.t3 = 0, __ractx.v4
		panic(_ra213d151Return)
	}
}
func (__ractx *_ra213d151Ctx) _ra213d151If1() {
	__ractx._ra213d151IfInit3()
	if __ractx._ra213d151Cond2() {
		__ractx._ra213d151Then4()
	}
}
func (__ractx *_ra213d151Ctx) _ra213d151Step5() {
	__ractx.v5 = time.Now().UnixMilli()
}
func (__ractx *_ra213d151Ctx) _ra213d151Step6() {
	__ractx.v6, __ractx.v7 = json.Marshal(baselineDisk{Time: __ractx.v5, Files: __ractx.v1.Files})
}
func (__ractx *_ra213d151Ctx) _ra213d151Cond8() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra213d151Ctx) _ra213d151Then9() {
	{
		__ractx.t2, __ractx.t3 = 0, __ractx.v7
		panic(_ra213d151Return)
	}
}
func (__ractx *_ra213d151Ctx) _ra213d151If7() {
	if __ractx._ra213d151Cond8() {
		__ractx._ra213d151Then9()
	}
}
func (__ractx *_ra213d151Ctx) _ra213d151Step10() {
	__ractx.v8 = filepath.Join(__ractx.v0.State(), baselineTmp)
}
func (__ractx *_ra213d151Ctx) _ra213d151Cond12() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra213d151Ctx) _ra213d151IfInit13() {
	__ractx.v9 = os.WriteFile(__ractx.v8, __ractx.v6, 0o644)
}
func (__ractx *_ra213d151Ctx) _ra213d151Then14() {
	{
		__ractx.t2, __ractx.t3 = 0, __ractx.v9
		panic(_ra213d151Return)
	}
}
func (__ractx *_ra213d151Ctx) _ra213d151If11() {
	__ractx._ra213d151IfInit13()
	if __ractx._ra213d151Cond12() {
		__ractx._ra213d151Then14()
	}
}
func (__ractx *_ra213d151Ctx) _ra213d151Cond16() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra213d151Ctx) _ra213d151IfInit17() {
	__ractx.v10 = os.Rename(__ractx.v8, filepath.Join(__ractx.v0.State(), baselineName))
}
func (__ractx *_ra213d151Ctx) _ra213d151Then18() {
	{
		__ractx.t2, __ractx.t3 = 0, __ractx.v10
		panic(_ra213d151Return)
	}
}
func (__ractx *_ra213d151Ctx) _ra213d151If15() {
	__ractx._ra213d151IfInit17()
	if __ractx._ra213d151Cond16() {
		__ractx._ra213d151Then18()
	}
}
