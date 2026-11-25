package gate

import (
	"path/filepath"
	"strings"
)

func (__ractx *_raf8625f78Ctx) _raf8625f78Step2() {
	__ractx.v2 = []depRule{{pkg: "world", denyReassay: true,
		desc: "world must not import any reassay/* package (it is one of th" +
			"e lowest layers of the dependency graph)"}, {pkg: "kernel",
		allowedReassay: map[string]bool{"reassay/world": true,
			"reassay/hlc": true}, desc: "kernel may import only world and hlc from reassay/*"},
		{pkg: "llm", allowedReassay: map[string]bool{"reassay/telemetry": true},
			desc: "llm may import only telemetry (to inject the W3C traceparent" +
				"); all other reassay/* packages are forbidden"},
		{pkg: "modelserver", forbidden: map[string]bool{"reassay/world": true,
			"reassay/fsman": true, "reassay/filesystem": true,
			"reassay/bash": true, "reassay/codemode": true},
			desc: "modelserver may own Session persistence but must not import " + "filesystem execution packages"},
		{pkg: "mcpserver", forbidden: map[string]bool{"reassay/fsman": true,
			"reassay/filesystem": true, "reassay/bash": true,
			"reassay/agent": true, "reassay/perm": true,
			"reassay/reversibility": true, "reassay/kernel": true},
			desc: "mcpserver must not import fsman/filesystem/bash/agent/perm/r" +
				"eversibility/kernel (execution goes through executor only)"},
		{pkg: "executor", allowedReassay: map[string]bool{"reassay/world": true,
			"reassay/kernel": true, "reassay/hlc": true, "reassay/filesystem": true,
			"reassay/bash": true, "reassay/agent": true, "reassay/perm": true,
			"reassay/reversibility": true, "reassay/auth": true,
			"reassay/llm": true, "reassay/telemetry": true},
			desc: "executor may import only world/kernel/hlc/filesystem/bash/ag" +
				"ent/perm/reversibility/auth/llm/telemetry from reassay/*; it" +
				" must not import store/modelserver/mcpserver/configuration"},
		{pkg: "store", denyReassay: true,
			desc: "store must not import any reassay/* package (persistence doe" + "s not depend back on upper layers)"}}
}
func (__ractx *_raf8625f78Ctx) _raf8625f78RangeValue4() {
	__ractx.t10 = __ractx.v2
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Step6() {
	__ractx.v4 = filepath.Join(__ractx.v1, "go", __ractx.v3.pkg)
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Step7() {
	__ractx.v5 = collectImports(__ractx.v0, __ractx.v4)
}
func (__ractx *_raf8625f78Ctx) _raf8625f78RangeValue9() {
	__ractx.t11 = __ractx.v5
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Cond12() bool {
	return __ractx.v8 == "reassay" || strings.HasPrefix(__ractx.v8, "reassay/")
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Step14() {
	__ractx.v6 = append(__ractx.v6, __ractx.v8)
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Then13() {
	__ractx._raf8625f78Step14()
}
func (__ractx *_raf8625f78Ctx) _raf8625f78If11() {
	if __ractx._raf8625f78Cond12() {
		__ractx._raf8625f78Then13()
	}
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Case16() bool {
	return __ractx.v3.forbidden[__ractx.v8]
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Step18() {
	__ractx.v7 = append(__ractx.v7, __ractx.v8)
}
