package modelserver_test

import (
	"net/http"
	"reassay/configuration"
)

func (__ractx *_raef97b09cCtx) _raef97b09cStep3() {
	__ractx.v4, __ractx.v5, __ractx.v6 = createConfiguration(__ractx.v0,
		__ractx.v3, configuration.Revision{Provider: __ractx.v1.URL(),
			Model: "config-model", Components: []configuration.Component{{Kind: "tool", ID: "bash"}}})
}
func (__ractx *_raef97b09cCtx) _raef97b09cStep4() {
	__ractx.v7, __ractx.v8 = newBindingServer(__ractx.v0, __ractx.v1, __ractx.v2)
}
func (__ractx *_raef97b09cCtx) _raef97b09cStep5() {
	__ractx.v9 = map[string]any{"id": "req-tool-filter",
		"configuration": map[string]any{"id": __ractx.v4,
			"revision": __ractx.v5.Revision, "digest": __ractx.v6},
		"messages": []any{map[string]any{"role": "user", "text": "hello"}},
		"tools":    []any{toolPayload("bash"), toolPayload("read")}}
}
func (__ractx *_raef97b09cCtx) _raef97b09cStep6() {
	__ractx.v10, __ractx.v11 = postJSON(__ractx.v0, __ractx.v8, __ractx.v7.Token(), "/v1/chat", __ractx.v9)
}
func (__ractx *_raef97b09cCtx) _raef97b09cCond8() bool {
	return __ractx.v10.StatusCode != http.StatusOK
}
func (__ractx *_raef97b09cCtx) _raef97b09cStep10() {
	__ractx.v0.Fatalf("status code %d: %s", __ractx.v10.StatusCode, __ractx.v11)
}
func (__ractx *_raef97b09cCtx) _raef97b09cThen9() {
	__ractx._raef97b09cStep10()
}
func (__ractx *_raef97b09cCtx) _raef97b09cIf7() {
	if __ractx._raef97b09cCond8() {
		__ractx._raef97b09cThen9()
	}
}
func (__ractx *_raef97b09cCtx) _raef97b09cStep11() {
	__ractx.v12 = __ractx.v1.last().tools
}
func (__ractx *_raef97b09cCtx) _raef97b09cCond13() bool {
	return len(__ractx.v12) != 1 || __ractx.v12[0] != "bash"
}
func (__ractx *_raef97b09cCtx) _raef97b09cStep15() {
	__ractx.v0.Fatalf("vendor received tools = %v, want only [bash] from the configuration", __ractx.v12)
}
func (__ractx *_raef97b09cCtx) _raef97b09cThen14() {
	__ractx._raef97b09cStep15()
}
func (__ractx *_raef97b09cCtx) _raef97b09cIf12() {
	if __ractx._raef97b09cCond13() {
		__ractx._raef97b09cThen14()
	}
}
func (__ractx *_raef97b09cCtx) execute() {
	__ractx._raef97b09cStep1()
	__ractx._raef97b09cStep2()
	__ractx._raef97b09cStep3()
	__ractx._raef97b09cStep4()
	__ractx._raef97b09cStep5()
	__ractx._raef97b09cStep6()
	__ractx._raef97b09cIf7()
	__ractx._raef97b09cStep11()
	__ractx._raef97b09cIf12()
}

var _raef97b09cReturn = &struct{}{}

type _raef97b09cLoop struct {
	id        int
	breakLoop bool
}

func _raef97b09cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raef97b09cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raef97b09cReturn {
		panic(value)
	}
}
func _raef97b09cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raef97b09cRecoverLoop(id, recover())
	}()
	fn()
	return
}
