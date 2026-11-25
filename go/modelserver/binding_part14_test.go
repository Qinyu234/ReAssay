package modelserver_test

import (
	"net/http"
	"reassay/modelserver"
)

func (__ractx *_ra98128027Ctx) _ra98128027If16() {
	if __ractx._ra98128027Cond17() {
		__ractx._ra98128027Then18()
	}
}
func (__ractx *_ra98128027Ctx) _ra98128027Cond21() bool {
	return __ractx.v12.Unavailable == nil || len(__ractx.v12.Unavailable) != 0
}
func (__ractx *_ra98128027Ctx) _ra98128027Step23() {
	__ractx.v0.Fatalf("unavailable should be an empty array when there are no tool components, got %v",
		__ractx.v12.Unavailable)
}
func (__ractx *_ra98128027Ctx) _ra98128027Then22() {
	__ractx._ra98128027Step23()
}
func (__ractx *_ra98128027Ctx) _ra98128027If20() {
	if __ractx._ra98128027Cond21() {
		__ractx._ra98128027Then22()
	}
}
func (__ractx *_ra98128027Ctx) _ra98128027Step24() {
	__ractx.v10, __ractx.v11 = postJSON(__ractx.v0, __ractx.v8,
		__ractx.v7.Token(), "/v1/chat", map[string]any{"id": modelserver.NewRequestID(),
			"configuration": map[string]any{"id": __ractx.v4,
				"revision": __ractx.v5.Revision, "digest": __ractx.v6},
			"messages": []any{map[string]any{"role": "user", "text": "hello"}}, "tools": []any{toolPayload("bash")}})
}
func (__ractx *_ra98128027Ctx) _ra98128027Cond26() bool {
	return __ractx.v10.StatusCode != http.StatusOK
}
func (__ractx *_ra98128027Ctx) _ra98128027Step28() {
	__ractx.v0.Fatalf("chat status code without tool components %d: %s", __ractx.v10.StatusCode, __ractx.v11)
}
func (__ractx *_ra98128027Ctx) _ra98128027Then27() {
	__ractx._ra98128027Step28()
}
func (__ractx *_ra98128027Ctx) _ra98128027If25() {
	if __ractx._ra98128027Cond26() {
		__ractx._ra98128027Then27()
	}
}
func (__ractx *_ra98128027Ctx) _ra98128027Cond30() bool {
	return len(__ractx.v14) != 0
}
func (__ractx *_ra98128027Ctx) _ra98128027IfInit31() {
	__ractx.v14 = __ractx.v1.last().tools
}
func (__ractx *_ra98128027Ctx) _ra98128027Step33() {
	__ractx.v0.Fatalf("chat should not carry tools when there are no tool components, got %v", __ractx.v14)
}
func (__ractx *_ra98128027Ctx) _ra98128027Then32() {
	__ractx._ra98128027Step33()
}
func (__ractx *_ra98128027Ctx) _ra98128027If29() {
	__ractx._ra98128027IfInit31()
	if __ractx._ra98128027Cond30() {
		__ractx._ra98128027Then32()
	}
}
func (__ractx *_ra98128027Ctx) execute() {
	__ractx._ra98128027Step1()
	__ractx._ra98128027Step2()
	__ractx._ra98128027Step3()
	__ractx._ra98128027Step4()
	__ractx._ra98128027Step5()
	__ractx._ra98128027Step6()
	__ractx._ra98128027If7()
	{
		__ractx.v12 = *new(struct {
			Tools       []modelserver.Tool `json:"tools"`
			Unavailable []string           `json:"unavailable"`
		})
	}
	__ractx._ra98128027If11()
	__ractx._ra98128027If16()
	__ractx._ra98128027If20()
	__ractx._ra98128027Step24()
	__ractx._ra98128027If25()
	__ractx._ra98128027If29()
}

var _ra98128027Return = &struct{}{}

type _ra98128027Loop struct {
	id        int
	breakLoop bool
}
