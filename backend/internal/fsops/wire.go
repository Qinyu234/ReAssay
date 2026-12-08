package fsops

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
)

type FsCatResponse struct {
	ContentBase64 string `json:"content_base64"`
	Truncated     bool   `json:"truncated"`
}

func (r CatResult) ToWire() FsCatResponse {
	return FsCatResponse{
		ContentBase64: base64.StdEncoding.EncodeToString(r.Content),
		Truncated:     r.Truncated,
	}
}

type FsSedRResponse struct {
	Lines      []string `json:"lines"`
	TotalLines int      `json:"total_lines"`
}

func (r SedRResult) ToWire() FsSedRResponse {
	return FsSedRResponse(r)
}

type FsCatParams struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line,omitempty"`
	EndLine   int    `json:"end_line,omitempty"`
}

type FsSedRParams struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
}

func DecodeCatParams(raw json.RawMessage) (FsCatParams, error) {
	var p FsCatParams
	if err := decodeStrict(raw, &p); err != nil {
		return FsCatParams{}, err
	}
	if p.Path == "" {
		return FsCatParams{}, newError(CodeInvalidArg, "fs_cat requires path")
	}
	return p, nil
}

func DecodeSedRParams(raw json.RawMessage) (FsSedRParams, error) {
	var p FsSedRParams
	if err := decodeStrict(raw, &p); err != nil {
		return FsSedRParams{}, err
	}
	if p.Path == "" {
		return FsSedRParams{}, newError(CodeInvalidArg, "fs_sed_r requires path")
	}
	if err := validateWindow(p.StartLine, p.EndLine); err != nil {
		return FsSedRParams{}, err
	}
	return p, nil
}

func CatArgsFromParams(p FsCatParams, baseSnapID string) CatArgs {
	return CatArgs{Path: p.Path, BaseSnapID: baseSnapID}
}

func SedRArgsFromParams(p FsSedRParams, baseSnapID string) SedRArgs {
	return SedRArgs{
		Path:       p.Path,
		BaseSnapID: baseSnapID,
		StartLine:  p.StartLine,
		EndLine:    p.EndLine,
	}
}

func decodeStrict(raw json.RawMessage, dst any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return wrapErrorf(CodeInvalidArg, err, "invalid arguments")
	}
	if dec.More() {
		return newError(CodeInvalidArg, "trailing data after arguments")
	}
	return nil
}
