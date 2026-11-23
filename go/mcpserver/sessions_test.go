package mcpserver_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"reassay/store"
)

type sessionReply struct {
	ID        string        `json:"id"`
	Project   string        `json:"project"`
	Cwd       string        `json:"cwd"`
	Provider  string        `json:"provider"`
	Model     string        `json:"model"`
	CreatedAt int64         `json:"created_at"`
	Events    []store.Event `json:"events"`
}

type sessionListReply struct {
	Sessions []struct {
		ID        string `json:"id"`
		Project   string `json:"project"`
		Cwd       string `json:"cwd"`
		Provider  string `json:"provider"`
		Model     string `json:"model"`
		CreatedAt int64  `json:"created_at"`
		Events    int    `json:"events"`
	} `json:"sessions"`
}

func TestSessionLifecycle(t *testing.T) {
	f := newFixture(t)

	if response, _ := f.do(t, http.MethodGet, "/v1/sessions", "", nil); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("不带令牌列会话：状态码 %d，期望 401", response.StatusCode)
	}
	createBody := `{"cwd":` + quoteJSON(f.root) + `,"provider":"p","model":"m"}`
	if response, _ := f.do(t, http.MethodPost, "/v1/sessions", "", strings.NewReader(createBody)); response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("不带令牌建会话：状态码 %d，期望 401", response.StatusCode)
	}

	response, raw := f.do(t, http.MethodPost, "/v1/sessions", f.server.Token(), strings.NewReader(createBody))
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("建会话：状态码 %d：%s", response.StatusCode, raw)
	}
	var created sessionReply
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatalf("建会话回应读不出来：%v", err)
	}
	if created.ID == "" || created.Cwd != f.root || created.Provider != "p" || created.Model != "m" {
		t.Fatalf("建出来的会话 = %+v", created)
	}
	if created.CreatedAt == 0 {
		t.Fatalf("created_at 没写：%+v", created)
	}
	if created.Events == nil || len(created.Events) != 0 {
		t.Fatalf("新会话事件该是空数组：%+v", created.Events)
	}

	response, raw = f.do(t, http.MethodGet, "/v1/sessions", f.server.Token(), nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("列会话：状态码 %d：%s", response.StatusCode, raw)
	}
	var list sessionListReply
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatalf("会话列表读不出来：%v", err)
	}
	found := false
	for _, item := range list.Sessions {
		if item.ID == created.ID {
			found = true
			if item.Events != 0 {
				t.Fatalf("新会话的事件数 = %d，期望 0", item.Events)
			}
		}
		if item.ID == f.session.ID() && item.Events != 1 {
			t.Fatalf("样例会话的事件数 = %d，期望 1", item.Events)
		}
	}
	if !found {
		t.Fatalf("列表里没有刚建的会话：%+v", list.Sessions)
	}

	response, raw = f.do(t, http.MethodGet, "/v1/sessions/"+created.ID, f.server.Token(), nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("取会话：状态码 %d：%s", response.StatusCode, raw)
	}
	var got sessionReply
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatalf("会话读不出来：%v", err)
	}
	if got.ID != created.ID || got.Provider != "p" {
		t.Fatalf("取回来的会话 = %+v", got)
	}

	if response, _ := f.do(t, http.MethodGet, "/v1/sessions/no-such", f.server.Token(), nil); response.StatusCode != http.StatusNotFound {
		t.Fatalf("不存在的会话：状态码 %d，期望 404", response.StatusCode)
	}

	appendBody := `{"type":"message","role":"user","content":"加一条"}`
	response, raw = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/append", f.server.Token(), strings.NewReader(appendBody))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("追加：状态码 %d：%s", response.StatusCode, raw)
	}
	var appended store.Event
	if err := json.Unmarshal(raw, &appended); err != nil {
		t.Fatalf("追加回应读不出来：%v", err)
	}
	if appended.Seq != 0 || appended.Time == 0 || appended.Content != "加一条" {
		t.Fatalf("追加后的事件 = %+v", appended)
	}

	response, _ = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/append", f.server.Token(), strings.NewReader(`{"seq":9,"type":"message"}`))
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("带 seq 追加：状态码 %d，期望 400", response.StatusCode)
	}
	response, _ = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/append", f.server.Token(), strings.NewReader(`{"type":"kill"}`))
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("追加 kill：状态码 %d，期望 400", response.StatusCode)
	}

	response, raw = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/kill", f.server.Token(), strings.NewReader(`{"reason":"测完了"}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("终止：状态码 %d：%s", response.StatusCode, raw)
	}
	var killed struct {
		Session string `json:"session"`
		Killed  bool   `json:"killed"`
		Reason  string `json:"reason"`
	}
	if err := json.Unmarshal(raw, &killed); err != nil {
		t.Fatalf("终止回应读不出来：%v", err)
	}
	if killed.Session != created.ID || !killed.Killed || killed.Reason != "测完了" {
		t.Fatalf("终止回应 = %+v", killed)
	}

	response, _ = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/kill", f.server.Token(), strings.NewReader(`{"reason":"再试"}`))
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("第二次终止：状态码 %d，期望 409", response.StatusCode)
	}
	response, _ = f.do(t, http.MethodPost, "/v1/sessions/"+created.ID+"/append", f.server.Token(), strings.NewReader(`{"type":"message","content":"死后加"}`))
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("终止后追加：状态码 %d，期望 409", response.StatusCode)
	}
}

func TestSendAfterKillIs409(t *testing.T) {
	fake := newFakeModel(t)
	f := newFixtureWith(t, withModel(fake), nil)

	response, raw := f.do(t, http.MethodPost, "/v1/sessions/"+f.session.ID()+"/kill", f.server.Token(), strings.NewReader(`{"reason":"停"}`))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("终止：状态码 %d：%s", response.StatusCode, raw)
	}
	before := len(f.files(t).Events)

	response, raw = f.send(t, f.session.ID(), sendBody("还要做", 0))
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("终止后 send：状态码 %d，期望 409：%s", response.StatusCode, raw)
	}
	after := len(f.files(t).Events)
	if after != before {
		t.Fatalf("终止后 send 写了事件：%d -> %d", before, after)
	}
	if requests := fake.requests(); len(requests) != 0 {
		t.Fatalf("终止后 send 打到了模型 %d 次", len(requests))
	}
}

func quoteJSON(value string) string {
	raw, _ := json.Marshal(value)
	return string(raw)
}
