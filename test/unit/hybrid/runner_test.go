package hybrid

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

const hybridToken = "hybrid-token-123"
const hybridVersion = "hybrid-v1"

type server interface {
	Handler() http.Handler
	Close() error
}

type implementation struct {
	label   string
	root    string
	work    string
	work2   string
	work3   string
	server  server
	handler http.Handler
}

type session struct {
	t      *testing.T
	impl   *implementation
	values map[string]any
}

type response struct {
	status int
	body   []byte
	data   map[string]any
}

type step struct {
	name       string
	method     string
	path       func(*session) string
	body       func(*session) string
	host       string
	noHost     bool
	headers    map[string]string
	noAuth     bool
	rejection  bool
	diffStatus bool
	wantStatus int
	wantCode   string
	check      func(*testing.T, *session, response)
}

type factory func(root string) (server, error)

func newImplementation(t *testing.T, label string, makeServer factory) *implementation {
	t.Helper()
	root := t.TempDir()
	work := filepath.Join(root, "work")
	if err := os.MkdirAll(work, 0o700); err != nil {
		t.Fatalf("%s: create workspace root: %v", label, err)
	}
	work2 := filepath.Join(root, "work2")
	if err := os.MkdirAll(work2, 0o700); err != nil {
		t.Fatalf("%s: create second workspace root: %v", label, err)
	}
	work3 := filepath.Join(root, "work3")
	if err := os.MkdirAll(work3, 0o700); err != nil {
		t.Fatalf("%s: create third workspace root: %v", label, err)
	}
	srv, err := makeServer(root)
	if err != nil {
		t.Fatalf("%s: construct server: %v", label, err)
	}
	impl := &implementation{label: label, root: root, work: work, work2: work2, work3: work3, server: srv, handler: srv.Handler()}
	t.Cleanup(func() {
		if err := srv.Close(); err != nil {
			t.Errorf("%s: close server: %v", label, err)
		}
	})
	return impl
}

func runScenario(t *testing.T, name string, makeA, makeB factory, steps []step) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		a := newImplementation(t, "A", makeA)
		b := newImplementation(t, "B", makeB)
		sa := &session{t: t, impl: a, values: map[string]any{}}
		sb := &session{t: t, impl: b, values: map[string]any{}}
		for _, current := range steps {
			t.Run(current.name, func(t *testing.T) {
				sa.t = t
				sb.t = t
				ra := executeStep(t, sa, current)
				rb := executeStep(t, sb, current)
				compareResponses(t, current, ra, rb)
				if current.check != nil {
					current.check(t, sa, ra)
					current.check(t, sb, rb)
				}
			})
		}
	})
}

func executeStep(t *testing.T, s *session, current step) response {
	t.Helper()
	method := current.method
	if method == "" {
		method = http.MethodGet
	}
	target := "/"
	if current.path != nil {
		target = current.path(s)
	}
	body := ""
	if current.body != nil {
		body = current.body(s)
	}
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	host := "localhost:8080"
	if current.host != "" {
		host = current.host
	}
	if current.noHost {
		host = ""
	}
	req.Host = host
	if !current.noAuth {
		req.Header.Set("Authorization", "Bearer "+hybridToken)
	}
	for key, value := range current.headers {
		req.Header.Set(key, value)
	}
	recorder := httptest.NewRecorder()
	s.impl.handler.ServeHTTP(recorder, req)
	result := response{status: recorder.Code, body: recorder.Body.Bytes()}
	_ = json.Unmarshal(result.body, &result.data)
	if current.wantStatus != 0 && result.status != current.wantStatus {
		t.Errorf("%s %s: status got %d, want %d; body=%s", s.impl.label, target, result.status, current.wantStatus, trimBody(result.body))
	}
	if current.wantCode != "" {
		got, ok := errorCode(result)
		if !ok || got != current.wantCode {
			t.Errorf("%s %s: error code got %q, want %q; body=%s", s.impl.label, target, got, current.wantCode, trimBody(result.body))
		}
	}
	return result
}

func compareResponses(t *testing.T, current step, a, b response) {
	t.Helper()
	if a.status != b.status {
		equivalentRejection := current.rejection && a.status >= 400 && a.status <= 404 && b.status >= 400 && b.status <= 404
		if !current.diffStatus && !equivalentRejection {
			t.Errorf("status differs: A=%d B=%d A-body=%s B-body=%s", a.status, b.status, trimBody(a.body), trimBody(b.body))
			return
		}
	}
	if current.diffStatus {
		return
	}
	ac, aok := errorCode(a)
	bc, bok := errorCode(b)
	if aok || bok {
		if ac != bc && !equivalentRejectionCode(ac, bc) {
			t.Errorf("error code differs: A=%q B=%q A-body=%s B-body=%s", ac, bc, trimBody(a.body), trimBody(b.body))
		}
		return
	}
	if a.data == nil || b.data == nil {
		if a.data == nil && b.data != nil {
			t.Logf("A response is not JSON, B has JSON keys: %v", keysOf(b.data))
		}
		if b.data == nil && a.data != nil {
			t.Logf("B response is not JSON, A has JSON keys: %v", keysOf(a.data))
		}
		return
	}
	compareValue(t, "$", a.data, b.data)
}

func compareValue(t *testing.T, path string, a, b any) {
	t.Helper()
	if isVolatile(a) || isVolatile(b) {
		return
	}
	switch av := a.(type) {
	case map[string]any:
		bv, ok := b.(map[string]any)
		if !ok {
			t.Errorf("%s: shape differs: A is object, B is %T", path, b)
			return
		}
		for key, value := range av {
			other, exists := bv[key]
			if !exists {
				t.Logf("%s.%s: additive difference: present only in A", path, key)
				continue
			}
			if volatileKey(key) {
				continue
			}
			compareValue(t, path+"."+key, value, other)
		}
		for key := range bv {
			if _, exists := av[key]; !exists {
				t.Logf("%s.%s: additive difference: present only in B", path, key)
			}
		}
	case []any:
		bv, ok := b.([]any)
		if !ok {
			t.Errorf("%s: shape differs: A is array, B is %T", path, b)
			return
		}
		if len(av) != len(bv) {
			t.Errorf("%s: array length differs: A=%d B=%d", path, len(av), len(bv))
			return
		}
		for index := range av {
			compareValue(t, fmt.Sprintf("%s.%d", path, index), av[index], bv[index])
		}
	default:
		if !reflect.DeepEqual(a, b) {
			t.Errorf("%s: value differs: A=%v B=%v", path, a, b)
		}
	}
}

var volatilePattern = regexp.MustCompile(`^[a-z]{2,12}_[0-9a-f]{12,}$`)
var hashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
var timestampPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T`)

func isVolatile(value any) bool {
	text, ok := value.(string)
	if !ok {
		return false
	}
	return volatilePattern.MatchString(text) || hashPattern.MatchString(text) || timestampPattern.MatchString(text)
}

func volatileKey(key string) bool {
	switch key {
	case "time", "created_at", "updated_at", "registered_at", "started_at", "finished_at", "prepared_at", "archived_at", "timestamp", "node", "at", "start", "end":
		return true
	case "root", "next_seq", "sequence", "next_after", "kind", "reason", "source", "raw", "command":
		return true
	default:
		return false
	}
}

func equivalentRejectionCode(a, b string) bool {
	allowed := map[string]bool{"invalid_input": true, "invalid_command": true, "path_unsafe": true, "not_found": true, "forbidden": true}
	return allowed[a] && allowed[b]
}

func errorCode(res response) (string, bool) {
	if res.data == nil {
		return "", false
	}
	envelope, ok := res.data["error"].(map[string]any)
	if !ok {
		return "", false
	}
	code, ok := envelope["code"].(string)
	if !ok {
		return "", false
	}
	return code, true
}

func keysOf(value map[string]any) []string {
	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	return keys
}

func trimBody(body []byte) string {
	text := strings.TrimSpace(string(body))
	if len(text) > 400 {
		return text[:400] + "..."
	}
	return text
}

func field(res response, path string) (any, bool) {
	var current any = res.data
	for _, part := range strings.Split(path, ".") {
		switch typed := current.(type) {
		case map[string]any:
			current, _ = typed[part]
		case []any:
			index := 0
			if _, err := fmt.Sscanf(part, "%d", &index); err != nil || index < 0 || index >= len(typed) {
				return nil, false
			}
			current = typed[index]
		default:
			return nil, false
		}
	}
	return current, current != nil
}

func expectField(t *testing.T, res response, path string, want any) {
	t.Helper()
	got, ok := field(res, path)
	if !ok {
		t.Errorf("field %s missing in %s", path, trimBody(res.body))
		return
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("field %s: got %v, want %v", path, got, want)
	}
}

func expectPathField(t *testing.T, s *session, res response, path string) {
	t.Helper()
	got, ok := field(res, path)
	if !ok {
		t.Errorf("field %s missing in %s", path, trimBody(res.body))
		return
	}
	text, ok := got.(string)
	if !ok {
		t.Errorf("field %s is not a path: %v", path, got)
		return
	}
	left, leftErr := os.Stat(text)
	right, rightErr := os.Stat(s.impl.work)
	if leftErr != nil || rightErr != nil || !os.SameFile(left, right) {
		t.Errorf("field %s: got %q, want workspace root %q", path, text, s.impl.work)
	}
}

func expectStatus(res response, status int) bool {
	return res.status == status
}

func expectCode(t *testing.T, res response, code string) {
	t.Helper()
	got, ok := errorCode(res)
	if !ok {
		t.Errorf("error envelope missing in %s", trimBody(res.body))
		return
	}
	if got != code {
		t.Errorf("error code: got %q, want %q", got, code)
	}
}

func capture(t *testing.T, s *session, res response, key, path string) {
	t.Helper()
	value, ok := field(res, path)
	if !ok {
		t.Errorf("capture %s: field %s missing in %s", key, path, trimBody(res.body))
		return
	}
	text, ok := value.(string)
	if !ok {
		t.Errorf("capture %s: field %s is not a string: %v", key, path, value)
		return
	}
	s.values[key] = text
}

func (s *session) id(key string) string {
	value, ok := s.values[key].(string)
	if !ok {
		s.t.Fatalf("session value %q is not set", key)
	}
	return value
}

func (s *session) number(key string) float64 {
	value, ok := s.values[key].(float64)
	if !ok {
		s.t.Fatalf("session number %q is not set", key)
	}
	return value
}

func captureNumber(t *testing.T, s *session, res response, key, path string) {
	t.Helper()
	value, ok := field(res, path)
	if !ok {
		t.Errorf("capture %s: field %s missing in %s", key, path, trimBody(res.body))
		return
	}
	number, ok := value.(float64)
	if !ok {
		t.Errorf("capture %s: field %s is not a number: %v", key, path, value)
		return
	}
	s.values[key] = number
}

func dynamicPath(key, suffix string) func(*session) string {
	return func(s *session) string { return "/api/" + s.id(key) + suffix }
}

func opPath(key, suffix string) func(*session) string {
	return func(s *session) string { return "/api/operations/" + s.id(key) + suffix }
}

func configPath(key, suffix string) func(*session) string {
	return func(s *session) string { return "/api/configurations/" + s.id(key) + suffix }
}

func sessionPath(key, suffix string) func(*session) string {
	return func(s *session) string { return "/api/sessions/" + s.id(key) + suffix }
}

func bodyOf(value string) func(*session) string {
	return func(*session) string { return value }
}

func requestBody(data any) string {
	encoded, err := json.Marshal(data)
	if err != nil {
		panic(err)
	}
	return string(encoded)
}

func withTimeout(t *testing.T, name string, run func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		run()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Errorf("%s: exceeded 5s", name)
	}
}

func rawA(root string) (server, error) {
	return newA(root, hybridToken, hybridVersion)
}

func rawB(root string) (server, error) {
	return newB(root, hybridToken, hybridVersion)
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return string(data)
}

func writeFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func countBytes(text string) int {
	return len([]byte(text))
}

func containsText(haystack, needle string) bool {
	return bytes.Contains([]byte(haystack), []byte(needle))
}
