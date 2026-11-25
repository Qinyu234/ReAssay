package llm

import (
	"bytes"
	"encoding/json"
)

func decodeJSON(b []byte, v any) error {
	return json.Unmarshal(b, v)
}

func marshal(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\n"), nil
}
