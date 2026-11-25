package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reassay/llm"
	"testing"
)

type fakeExec struct {
	commands []string
	calls    []string
	result   Result
}

func (f *fakeExec) Run(_ context.Context, command, call string) Result {
	f.commands = append(f.commands, command)
	f.calls = append(f.calls, call)
	return f.result
}
func script(t *testing.T, rounds [][]string) (*httptest.Server, *[]map[string]any) {
	t.Helper()
	var bodies []map[string]any
	i := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		bodies = append(bodies, m)
		w.Header().Set("Content-Type", "text/event-stream")
		fl, _ := w.(http.Flusher)
		frames := []string{"data: [DONE]\n\n"}
		if i < len(rounds) {
			frames = rounds[i]
		}
		i++
		for _, f := range frames {
			fmt.Fprint(w, f)
			if fl != nil {
				fl.Flush()
			}
		}
	}))
	t.Cleanup(srv.Close)
	return srv, &bodies
}
func toolCallRound(id, args1, args2 string) []string {
	return []string{`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"id":"` +
		id + `","type":"function","function":{"name":"bash","arguments":` + quote(args1) + `}}]}}]}` + "\n\n",
		`data: {"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":` +
			quote(args2) + `}}]}}]}` + "\n\n", "data: [DONE]\n\n"}
}
func textRound(text string) []string {
	return []string{`data: {"choices":[{"delta":{"content":` + quote(text) + `}}]}` + "\n\n", "data: [DONE]\n\n"}
}
func quote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}
func newRunner(srvURL string, exec Executor) *Runner {
	return &Runner{Client: &llm.Client{HTTP: http.DefaultClient, Key: func(string) (string, error) {
		return "k", nil
	}}, Exec: exec}
}
func TestRunExecutesToolAndContinues(t *testing.T) {
	__ractx := &_ra2e40c336Ctx{v0: t}
	defer func() {
		value := recover()
		_ra2e40c336RecoverReturn(value)
	}()
	defer func() {
		_ra2e40c336RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2e40c336Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *[]map[string]any
	v3     *fakeExec
	v4     *Runner
	v5     *llm.Response
	v6     error
	v7     []any
	v8     map[string]any
	v9     bool
	v10    map[string]any
	defers []func()
}

func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step1() {
	__ractx.v1, __ractx.v2 = script(__ractx.v0,
		[][]string{toolCallRound("call_1", `{"comm`, `and":"echo hi"}`), textRound("done")})
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step2() {
	__ractx.v3 = &fakeExec{result: Result{Output: "hi\n", ExitCode: 0}}
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step3() {
	__ractx.v4 = newRunner(__ractx.v1.URL, __ractx.v3)
}
