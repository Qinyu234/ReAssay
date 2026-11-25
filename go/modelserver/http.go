package modelserver

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxBody = 16 << 20

const maxPrincipalRunes = 256

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func readBody(r *http.Request) ([]byte, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		return nil, wrapFail(errInvalid, err, "failed to read request body: "+err.Error())
	}
	if len(raw) > maxBody {
		return nil, fail(errTooLarge, "request body exceeds %d bytes", maxBody)
	}
	return raw, nil
}

func decodeJSON(r *http.Request, target any) error {
	raw, err := readBody(r)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fail(errInvalid, "request body is not valid JSON: %v", err)
	}
	return ensureEOF(decoder)
}

func ensureEOF(decoder *json.Decoder) error {
	var extra any
	err := decoder.Decode(&extra)
	if errorsIsEOF(err) {
		return nil
	}
	return fail(errInvalid, "request body must contain one JSON value")
}

func errorsIsEOF(err error) bool { return err == io.EOF }

func requestPrincipal(r *http.Request) (string, error) {
	principal := strings.TrimSpace(r.Header.Get("X-ReAssay-User"))
	if !validPrincipal(principal) {
		return "", fail(errInvalid, "X-ReAssay-User must name the authenticated principal")
	}
	return principal, nil
}

func validPrincipal(principal string) bool {
	if principal == "" || utf8.RuneCountInString(principal) > maxPrincipalRunes {
		return false
	}
	return !strings.ContainsFunc(principal, unicode.IsControl)
}
