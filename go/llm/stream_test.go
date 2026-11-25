package llm

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func sse(t *testing.T, frames []string) (*httptest.Server, *capture) {
	t.Helper()
	c := &capture{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c.path = r.URL.Path
		c.query = r.URL.RawQuery
		c.header = r.Header.Clone()
		if r.Body != nil {
			c.body, _ = io.ReadAll(r.Body)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		fl, _ := w.(http.Flusher)
		for _, f := range frames {
			fmt.Fprint(w, f)
			if fl != nil {
				fl.Flush()
			}
			time.Sleep(20 * time.Millisecond)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, c
}
func streamInto(t *testing.T, provider string, onDelta func(string)) (*Response, error) {
	t.Helper()
	return Stream(context.Background(), client(),
		Request{Provider: provider, Model: "m", Messages: []Message{{Role: "user", Text: "are you there"}}}, onDelta)
}
func TestStreamOpenAIChat(t *testing.T) {
	__ractx := &_ra88efbd90Ctx{v0: t}
	defer func() {
		value := recover()
		_ra88efbd90RecoverReturn(value)
	}()
	defer func() {
		_ra88efbd90RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra88efbd90Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *capture
	v3     strings.Builder
	v4     *Response
	v5     error
	v6     map[string]any
	v7     map[string]any
	v8     string
	defers []func()
}

func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step1() {
	__ractx.v1, __ractx.v2 = sse(__ractx.v0,
		[]string{`data: {"model":"deepseek-flash","choices":[{"delta":{"role":"assistant"}}]}` + "\n\n",
			`data: {"model":"deepseek-flash","choices":[{"delta":{"content":"hel"}}]}` + "\n\n",
			`data: {"model":"deepseek-flash","choices":[{"delta":{"content":"lo"}}]}` + "\n\n",
			"data: {\"choices\":[],\"usage\":{\"prompt_tokens\":100,\"completion" +
				"_tokens\":2,\"completion_tokens_details\":{\"reasoning_tokens\":1" +
				"},\"prompt_tokens_details\":{\"cached_tokens\":64}}}" + "\n\n", "data: [DONE]\n\n"})
	register(__ractx.v0, "t-oai", __ractx.v1.URL, OpenAIChat, authBearer)
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step2() {
	__ractx.v4, __ractx.v5 = streamInto(__ractx.v0, "t-oai", func(d string) {
		__ractx.v3.WriteString(d)
	})
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Cond4() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step6() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Then5() {
	__ractx._ra88efbd90Step6()
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90If3() {
	if __ractx._ra88efbd90Cond4() {
		__ractx._ra88efbd90Then5()
	}
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Cond8() bool {
	return __ractx.v3.String() != "hello" || __ractx.v4.Text != "hello"
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Step10() {
	__ractx.v0.Fatalf("concatenation is wrong: %q / %q", __ractx.v3.String(), __ractx.v4.Text)
}
func (__ractx *_ra88efbd90Ctx) _ra88efbd90Then9() {
	__ractx._ra88efbd90Step10()
}
