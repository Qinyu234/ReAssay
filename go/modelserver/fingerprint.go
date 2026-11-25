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
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func validContextDigest(value string) bool {
	if value == "" || len(value) != 64 {
		return false
	}
	for _, r := range value {
		if !lowerHex(r) {
			return false
		}
	}
	return true
}

func lowerHex(r rune) bool {
	return r >= '0' && r <= '9' || r >= 'a' && r <= 'f'
}
