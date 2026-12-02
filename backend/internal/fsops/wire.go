package fsops

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
)

// This file is the wire boundary for the two fs_* RPCs pinned by
// docs/api_contract.md §1.5:
//
//	fs_cat({ path, base_snap_id }) -> { content_base64, truncated }
//	fs_sed_r({ path, base_snap_id, start_line, end_line })
//	    -> { lines, total_lines }
//
// Mappers are the only place base64 and JSON field names exist. Operators deal in
// []byte and never in encodings, so a change to the wire shape cannot reach the
// effect logic (style.md §5.1: map to wire codes at the boundary, nowhere else).

// FsCatResponse is the fs_cat wire response.
type FsCatResponse struct {
	// ContentBase64 is the content, encoded. The field is a string on the wire by
	// contract, so encoding happens here and only here.
	ContentBase64 string `json:"content_base64"`
	Truncated     bool   `json:"truncated"`
}

// ToWire encodes a CatResult for the gateway.
func (r CatResult) ToWire() FsCatResponse {
	return FsCatResponse{
		ContentBase64: base64.StdEncoding.EncodeToString(r.Content),
		Truncated:     r.Truncated,
	}
}

// FsSedRResponse is the fs_sed_r wire response.
type FsSedRResponse struct {
	Lines      []string `json:"lines"`
	TotalLines int      `json:"total_lines"`
}

// ToWire maps a SedRResult onto the wire shape.
func (r SedRResult) ToWire() FsSedRResponse {
	return FsSedRResponse{Lines: r.Lines, TotalLines: r.TotalLines}
}

// FsCatParams is the fs_cat request as it arrives inside
// tools/call params.arguments (schema_and_contracts.md §3).
type FsCatParams struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line,omitempty"`
	EndLine   int    `json:"end_line,omitempty"`
}

// FsSedRParams is the fs_sed_r request inside params.arguments.
type FsSedRParams struct {
	Path      string `json:"path"`
	StartLine int    `json:"start_line"`
	EndLine   int    `json:"end_line"`
}

// DecodeCatParams strictly decodes fs_cat arguments. Unknown fields are refused:
// the wire contract is closed, and silently dropping a field is how a caller ends up
// believing it set something it did not (style.md §5.2, fail fast at the boundary).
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

// DecodeSedRParams strictly decodes fs_sed_r arguments and validates the window,
// so a bad window is refused before the gateway even reaches the operator.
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

// CatArgsFromParams applies the envelope-level base_snap_id to decoded arguments.
// The snapshot id lives beside arguments in the tools/call params, not inside them,
// so it is threaded explicitly rather than re-parsed from the arguments blob.
func CatArgsFromParams(p FsCatParams, baseSnapID string) CatArgs {
	return CatArgs{Path: p.Path, BaseSnapID: baseSnapID}
}

// SedRArgsFromParams applies base_snap_id to decoded arguments.
func SedRArgsFromParams(p FsSedRParams, baseSnapID string) SedRArgs {
	return SedRArgs{
		Path:       p.Path,
		BaseSnapID: baseSnapID,
		StartLine:  p.StartLine,
		EndLine:    p.EndLine,
	}
}

// decodeStrict decodes one JSON value, refusing unknown fields and trailing data.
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
