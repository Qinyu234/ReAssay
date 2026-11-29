package configuration

import (
	"bytes"
	"encoding/json"
)

func newStrictDecoder(data []byte) (*json.Decoder, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder, nil
}
