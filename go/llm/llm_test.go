package llm

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

type capture struct {
	path   string
	query  string
	header http.Header
	body   []byte
}

func fake(t *testing.T, reply string) (*httptest.Server, *capture) {
	t.Helper()
	c := &capture{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.path = r.URL.Path
		c.header = r.Header.Clone()
		c.body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv, c
}
func register(t *testing.T, name, base string, w Wire, a authKind) {
	t.Helper()
	Vendors[name] = Vendor{BaseURL: base, Wire: w, Auth: a, Env: "TEST_KEY"}
	t.Cleanup(func() {
		delete(Vendors, name)
	})
}
func client() *Client {
	return &Client{HTTP: http.DefaultClient, Key: func(string) (string, error) {
		return "sk-test", nil
	}}
}
func decodeBody(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("request body is not JSON: %v\n%s", err, b)
	}
	return m
}
func TestOpenAIChatCall(t *testing.T) {
	__ractx := &_ra39aae050Ctx{v0: t}
	defer func() {
		value := recover()
		_ra39aae050RecoverReturn(value)
	}()
	defer func() {
		_ra39aae050RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra39aae050Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *capture
	v3     *Response
	v4     error
	v5     string
	v6     map[string]any
	v7     []any
	defers []func()
}

func (__ractx *_ra39aae050Ctx) _ra39aae050Step1() {
	__ractx.v1, __ractx.v2 = fake(__ractx.v0,
		"{\n\t\t\"model\":\"deepseek-flash\",\n\t\t\"choices\":[{\"message\":{\"cont"+
			"ent\":\"hello\"}}],\n\t\t\"usage\":{\"prompt_tokens\":100,\"completion_"+
			"tokens\":7,\n\t\t         \"completion_tokens_details\":{\"reasonin"+
			"g_tokens\":3},\n\t\t         \"prompt_tokens_details\":{\"cached_to"+"kens\":80}}\n\t}")
	register(__ractx.v0, "test-oai", __ractx.v1.URL, OpenAIChat, authBearer)
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Step2() {
	__ractx.v3, __ractx.v4 = Call(context.Background(), client(),
		Request{Provider: "test-oai", Model: "deepseek-flash",
			System: "you are an assistant", Messages: []Message{{Role: "user", Text: "are you there"}}})
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Cond4() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Step6() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Then5() {
	__ractx._ra39aae050Step6()
}
func (__ractx *_ra39aae050Ctx) _ra39aae050If3() {
	if __ractx._ra39aae050Cond4() {
		__ractx._ra39aae050Then5()
	}
}
func (__ractx *_ra39aae050Ctx) _ra39aae050Cond8() bool {
	return __ractx.v2.path != "/chat/completions"
}
