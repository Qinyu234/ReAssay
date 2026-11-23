package mcpserver_test

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"reassay/configuration"
	"reassay/mcpserver"
	"reassay/modelserver"
	"reassay/store"
)

func seedConfiguration(t *testing.T, revision configuration.Revision) (string, configuration.Configuration, configuration.Revision, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "configurations.json")
	configStore, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("开配置库：%v", err)
	}
	configurationValue, revisionValue, err := configStore.Create("测试配置", revision)
	if err != nil {
		t.Fatalf("建配置：%v", err)
	}
	digest, err := configuration.Digest(revisionValue)
	if err != nil {
		t.Fatalf("算配置摘要：%v", err)
	}
	if err := configStore.Close(); err != nil {
		t.Fatalf("关配置库：%v", err)
	}
	return path, configurationValue, revisionValue, digest
}

func configurationBody(t *testing.T, prompt, provider, model, id string, revision int64, digest string) string {
	t.Helper()
	payload := map[string]any{
		"prompt": prompt,
		"configuration": map[string]any{
			"id": id, "revision": revision,
		},
	}
	if provider != "" {
		payload["provider"] = provider
	}
	if model != "" {
		payload["model"] = model
	}
	if digest != "" {
		payload["configuration"].(map[string]any)["digest"] = digest
	}
	raw, _ := json.Marshal(payload)
	return string(raw)
}

func hexDigest(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}

func TestSendUsesConfigurationBinding(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-bash", Name: "bash", Arguments: `{"command":"echo hi"}`,
		}}},
		modelserver.ChatResponse{Text: "做完了。"},
	)
	path, configurationValue, revisionValue, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1",
		Components: []configuration.Component{{Kind: "tool", ID: "bash"}},
		Budget:     configuration.Budget{MaxSteps: 3},
		Params:     configuration.Params{MaxOutput: 128, Temperature: 0.4},
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = path
	}, nil)

	body := configurationBody(t, "只许用 bash", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Stopped != "done" || reply.Steps != 2 {
		t.Fatalf("stopped=%q steps=%d", reply.Stopped, reply.Steps)
	}
	if reply.Configuration == nil {
		t.Fatalf("回应没带 configuration binding：%s", raw)
	}
	if reply.Configuration.ID != configurationValue.ID || reply.Configuration.Revision != revisionValue.Revision || reply.Configuration.Digest != digest {
		t.Fatalf("回应里的 binding = %+v", reply.Configuration)
	}
	if !hexDigest(reply.ContextDigest) {
		t.Fatalf("context_digest 不是 64 位小写十六进制：%q", reply.ContextDigest)
	}
	if reply.Capability == "" {
		t.Fatal("回应没带 capability 摘要")
	}
	if len(reply.Executions) != 1 || reply.Executions[0].Denied {
		t.Fatalf("executions = %+v", reply.Executions)
	}
	if reply.Executions[0].Operation == nil || reply.Executions[0].Operation.Kind != "execute" {
		t.Fatalf("execution 没带 operation：%+v", reply.Executions[0])
	}

	requests := fake.requests()
	if len(requests) != 2 {
		t.Fatalf("模型被调了 %d 次，期望 2 次", len(requests))
	}
	for index, request := range requests {
		if request.Configuration == nil {
			t.Fatalf("第 %d 次模型调用没带 configuration", index)
		}
		if request.Configuration.ID != configurationValue.ID ||
			request.Configuration.Revision != revisionValue.Revision ||
			request.Configuration.Digest != digest {
			t.Fatalf("第 %d 次模型调用的 configuration = %+v", index, request.Configuration)
		}
		if request.Provider != "fake" || request.Model != "fake-1" {
			t.Fatalf("第 %d 次模型调用没从配置补 provider/model：%+v", index, request)
		}
		if len(request.Tools) != 1 || request.Tools[0].Name != "bash" {
			t.Fatalf("第 %d 次模型调用的工具 = %+v，期望只有 bash", index, request.Tools)
		}
		if request.MaxTokens != 128 {
			t.Fatalf("第 %d 次模型调用的 max_tokens = %d", index, request.MaxTokens)
		}
		if request.Temperature == nil || *request.Temperature != 0.4 {
			t.Fatalf("第 %d 次模型调用的 temperature = %v", index, request.Temperature)
		}
		if !hexDigest(request.ContextDigest) {
			t.Fatalf("第 %d 次模型调用的 context_digest = %q", index, request.ContextDigest)
		}
	}

	session, err := f.store.Load(f.session.ID())
	if err != nil {
		t.Fatalf("重载会话：%v", err)
	}
	var contextEvents []store.Event
	for _, event := range session.Events {
		if event.Type == "context" {
			contextEvents = append(contextEvents, event)
		}
	}
	if len(contextEvents) != 2 {
		t.Fatalf("会话里有 %d 条 context 事件，期望 2 条", len(contextEvents))
	}
	for index, event := range contextEvents {
		if event.Configuration != configurationValue.ID ||
			event.ConfigurationRevision != revisionValue.Revision ||
			event.ConfigurationDigest != digest {
			t.Fatalf("第 %d 条 context 事件 = %+v", index, event)
		}
		if !hexDigest(event.ContextDigest) {
			t.Fatalf("第 %d 条 context 事件的摘要 = %q", index, event.ContextDigest)
		}
		if index < len(requests) && event.ContextDigest != requests[index].ContextDigest {
			t.Fatalf("第 %d 条 context 事件摘要 %q 与模型请求 %q 不一致", index, event.ContextDigest, requests[index].ContextDigest)
		}
	}
	if reply.ContextDigest != contextEvents[len(contextEvents)-1].ContextDigest {
		t.Fatalf("回应的 context_digest 与最后一条 context 事件不一致")
	}
}

func TestSendConfigurationWithoutToolComponents(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "没有工具。"})
	path, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1",
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = path
	}, nil)

	body := configurationBody(t, "说句话", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("模型被调了 %d 次，期望 1 次", len(requests))
	}
	if len(requests[0].Tools) == 0 {
		t.Fatalf("配置没有 persona/skill/tool 组件时应当放开全部工具，实际为空")
	}
}

func TestSendConfigurationReloadsRevisionPublishedAfterStart(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "新版做完了。"})
	path, configurationValue, _, _ := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1",
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = path
	}, nil)

	publisher, err := configuration.Open(path)
	if err != nil {
		t.Fatalf("开第二个配置库：%v", err)
	}
	t.Cleanup(func() {
		if err := publisher.Close(); err != nil {
			t.Errorf("关第二个配置库：%v", err)
		}
	})
	_, published, err := publisher.Publish(configurationValue.ID, 1, "测试配置", configuration.Revision{
		Provider: "fake", Model: "fake-2",
	})
	if err != nil {
		t.Fatalf("发布 revision 2：%v", err)
	}
	digest, err := configuration.Digest(published)
	if err != nil {
		t.Fatalf("算配置摘要：%v", err)
	}

	body := configurationBody(t, "用新版", "", "", configurationValue.ID, 2, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if reply.Configuration == nil || reply.Configuration.ID != configurationValue.ID ||
		reply.Configuration.Revision != 2 || reply.Configuration.Digest != digest {
		t.Fatalf("回应里的 binding = %+v，期望 revision 2", reply.Configuration)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("模型被调了 %d 次，期望 1 次", len(requests))
	}
	if requests[0].Configuration == nil || requests[0].Configuration.Revision != 2 {
		t.Fatalf("模型请求没带新修订：%+v", requests[0].Configuration)
	}
	if requests[0].Model != "fake-2" {
		t.Fatalf("模型请求的 model = %q，期望 fake-2", requests[0].Model)
	}
}

func TestSendConfigurationErrors(t *testing.T) {
	cases := []struct {
		name       string
		provider   string
		id         string
		revision   int64
		digest     string
		wantStatus int
	}{
		{name: "provider 不一致", provider: "other", id: "CONFIG", revision: 1, wantStatus: http.StatusBadRequest},
		{name: "缺配置", id: "configuration_missing", revision: 1, wantStatus: http.StatusNotFound},
		{name: "摘要不一致", id: "CONFIG", revision: 1, digest: strings.Repeat("0", 64), wantStatus: http.StatusConflict},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fake := newFakeModel(t)
			path, configurationValue, revisionValue, digest := seedConfiguration(t, configuration.Revision{
				Provider: "fake", Model: "fake-1",
				Components: []configuration.Component{{Kind: "tool", ID: "bash"}},
			})
			f := newFixtureWith(t, func(cfg *mcpserver.Config) {
				withModel(fake)(cfg)
				cfg.Provider = ""
				cfg.Model = ""
				cfg.ConfigurationsPath = path
			}, nil)
			id := tc.id
			if id == "CONFIG" {
				id = configurationValue.ID
			}
			revision := tc.revision
			if revision == 1 && id == configurationValue.ID {
				revision = revisionValue.Revision
			}
			useDigest := digest
			if tc.digest != "" {
				useDigest = tc.digest
			}
			body := configurationBody(t, "试试", tc.provider, "", id, revision, useDigest)
			response, raw := f.send(t, f.session.ID(), body)
			if response.StatusCode != tc.wantStatus {
				t.Fatalf("状态码 %d，期望 %d：%s", response.StatusCode, tc.wantStatus, raw)
			}
			if len(fake.requests()) != 0 {
				t.Fatalf("配置错误时不该调模型")
			}
		})
	}
}
