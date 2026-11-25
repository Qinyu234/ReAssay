package modelserver

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
)

type requestFingerprint struct {
	SessionID string      `json:"session_id,omitempty"`
	Endpoint  string      `json:"endpoint,omitempty"`
	Request   ChatRequest `json:"request"`
}

func requestDigest(req ChatRequest) string {
	probe := req
	probe.Stream = false
	probe.TimeoutMs = 0
	probe.ContextDigest = ""
	probe.binding = nil
	probe.client = nil
	payload := requestFingerprint{SessionID: req.sessionID, Endpoint: req.endpoint, Request: probe}
	raw, err := json.Marshal(payload)
	if err != nil {
		raw = []byte(fmt.Sprintf("%#v", payload))
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}
func prefixDigest(system string, tools []Tool) (string, error) {
	payload := struct {
		System string `json:"system"`
		Tools  []Tool `json:"tools"`
	}{System: system, Tools: tools}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
func sortedTools(tools []Tool) []Tool {
	out := append([]Tool(nil), tools...)
	sort.Slice(out, func(i, j int) bool {
		return out[i].Name < out[j].Name
	})
	return out
}
func validContextDigest(value string) (result1 bool) {
	__ractx := &_rac8b04ce5Ctx{v0: value}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_rac8b04ce5RecoverReturn(value)
	}()
	defer func() {
		_rac8b04ce5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rac8b04ce5Ctx struct {
	v0     string
	t1     bool
	v2     rune
	defers []func()
	t4     string
}

func (__ractx *_rac8b04ce5Ctx) _rac8b04ce5Cond2() bool {
	return __ractx.v0 == "" || len(__ractx.v0) != 64
}
func (__ractx *_rac8b04ce5Ctx) _rac8b04ce5Then3() {
	{
		__ractx.t1 = false
		panic(_rac8b04ce5Return)
	}
}
func (__ractx *_rac8b04ce5Ctx) _rac8b04ce5If1() {
	if __ractx._rac8b04ce5Cond2() {
		__ractx._rac8b04ce5Then3()
	}
}
func (__ractx *_rac8b04ce5Ctx) _rac8b04ce5RangeValue5() {
	__ractx.t4 = __ractx.v0
}
func (__ractx *_rac8b04ce5Ctx) _rac8b04ce5Cond8() bool {
	return !lowerHex(__ractx.v2)
}
func (__ractx *_rac8b04ce5Ctx) _rac8b04ce5Then9() {
	{
		__ractx.t1 = false
		panic(_rac8b04ce5Return)
	}
}
func (__ractx *_rac8b04ce5Ctx) _rac8b04ce5If7() {
	if __ractx._rac8b04ce5Cond8() {
		__ractx._rac8b04ce5Then9()
	}
}
func (__ractx *_rac8b04ce5Ctx) _rac8b04ce5Loop6() {
	__ractx._rac8b04ce5If7()
}
