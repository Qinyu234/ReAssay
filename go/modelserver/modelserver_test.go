package modelserver_test

import (
	"net/http"
	"net/http/httptest"
	"reassay/modelserver"
	"sync"
	"testing"
)

type fakeVendor struct {
	srv           *httptest.Server
	mu            sync.Mutex
	hits          int
	concurrent    int
	maxConcurrent int
	block         chan struct{}
	failFirst     int
	text          string
	tool          *modelserver.ToolCall
	auth          string
	model         string
	traceparent   string
	maxTokens     int
	temperature   *float64
	tools         []string
}
type vendorCall struct {
	hits        int
	auth        string
	model       string
	maxTokens   int
	temperature *float64
	tools       []string
	traceparent string
}

func newFakeVendor(t *testing.T) *fakeVendor {
	t.Helper()
	v := &fakeVendor{text: "done for this round."}
	v.srv = httptest.NewServer(http.HandlerFunc(v.handle))
	t.Cleanup(v.srv.Close)
	return v
}
func (v *fakeVendor) URL() string {
	return v.srv.URL
}
func (v *fakeVendor) Hits() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.hits
}
func (v *fakeVendor) MaxConcurrent() int {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.maxConcurrent
}
func (v *fakeVendor) last() vendorCall {
	v.mu.Lock()
	defer v.mu.Unlock()
	call := vendorCall{hits: v.hits, auth: v.auth, model: v.model,
		traceparent: v.traceparent, maxTokens: v.maxTokens, tools: append([]string{}, v.tools...)}
	if v.temperature != nil {
		value := *v.temperature
		call.temperature = &value
	}
	return call
}

type fakeVendorRequest struct {
	Stream      bool     `json:"stream"`
	Model       string   `json:"model"`
	MaxTokens   int      `json:"max_tokens"`
	Temperature *float64 `json:"temperature"`
	Tools       []struct {
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	} `json:"tools"`
}

func (v *fakeVendor) handle(w http.ResponseWriter, r *http.Request) {
	__ractx := &_ra998c7fffCtx{v0: v, v1: w, v2: r}
	defer func() {
		value := recover()
		_ra998c7fffRecoverReturn(value)
	}()
	defer func() {
		_ra998c7fffRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra998c7fffCtx struct {
	v0     *fakeVendor
	v1     http.ResponseWriter
	v2     *http.Request
	v3     fakeVendorRequest
	v4     int
	v5     <-chan struct{}
	v6     bool
	v7     string
	v8     *modelserver.ToolCall
	defers []func()
}

func (__ractx *_ra998c7fffCtx) _ra998c7fffStep1() {
	__ractx.v3 = readFakeVendorRequest(__ractx.v2)
}
