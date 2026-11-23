package mcpserver_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/configuration"
	"reassay/mcpserver"
	"reassay/modelserver"
	"reassay/persona"
	"reassay/store"
)

func openTestPersonas(t *testing.T) (string, *persona.Catalog) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "personas.json")
	catalog, err := persona.Open(path)
	if err != nil {
		t.Fatalf("开人格库：%v", err)
	}
	return path, catalog
}

func publishTestSkill(t *testing.T, catalog *persona.Catalog, value persona.Skill) persona.Skill {
	t.Helper()
	published, err := catalog.PublishSkill(value, 0)
	if err != nil {
		t.Fatalf("发布技能：%v", err)
	}
	return published
}

func publishTestPersona(t *testing.T, catalog *persona.Catalog, value persona.Persona, expected int64) persona.Persona {
	t.Helper()
	published, err := catalog.PublishPersona(value, expected)
	if err != nil {
		t.Fatalf("发布人格：%v", err)
	}
	return published
}

func TestSendPersonaComponentPinsRevision(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "钉住了。"})
	path, catalog := openTestPersonas(t)
	publishTestPersona(t, catalog, persona.Persona{ID: "pin", Name: "钉版", Prompt: "第一版人格"}, 0)
	publishTestPersona(t, catalog, persona.Persona{ID: "pin", Name: "钉版", Prompt: "第二版人格"}, 1)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "pin",
		Components: []configuration.Component{{Kind: "persona", ID: "pin", Version: "1"}},
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	body := configurationBody(t, "用钉住的人格", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("模型被调了 %d 次，期望 1 次", len(requests))
	}
	if !strings.Contains(requests[0].System, "第一版人格") {
		t.Fatalf("system 没用到钉住的第 1 版人格：\n%s", requests[0].System)
	}
	if strings.Contains(requests[0].System, "第二版人格") {
		t.Fatalf("system 用到了第 2 版人格：\n%s", requests[0].System)
	}
	reply := decodeSend(t, raw)
	if reply.Configuration == nil {
		t.Fatal("回应缺 configuration 绑定")
	}
	if reply.Configuration.PersonaID != "pin" || reply.Configuration.PersonaRevision != 1 {
		t.Fatalf("绑定人格 = %q@%d，期望 pin@1", reply.Configuration.PersonaID, reply.Configuration.PersonaRevision)
	}
	if !hexDigest(reply.Configuration.PersonaDigest) {
		t.Fatalf("绑定人格摘要 = %q，期望 64 位十六进制", reply.Configuration.PersonaDigest)
	}

	var contextEvent *store.Event
	events := f.files(t).Events
	for index := range events {
		if events[index].Type == "context" {
			contextEvent = &events[index]
		}
	}
	if contextEvent == nil {
		t.Fatal("没有 context 事件")
	}
	if contextEvent.Persona != "pin" || contextEvent.PersonaRevision != 1 || contextEvent.PersonaDigest == "" {
		t.Fatalf("context 事件人格审计 = %q@%d/%q", contextEvent.Persona, contextEvent.PersonaRevision, contextEvent.PersonaDigest)
	}
}

func TestSendAddsSkillBeyondPersona(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "按技能做了。"})
	path, catalog := openTestPersonas(t)
	publishTestSkill(t, catalog, persona.Skill{
		ID: "docs", Name: "查文档", Instructions: "先查本地文档。", Tools: []string{"read"},
	})
	publishTestPersona(t, catalog, persona.Persona{ID: "base", Name: "基础", Prompt: "基础人格。"}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "base",
		Components: []configuration.Component{{Kind: "skill", ID: "docs", Version: "1"}},
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	body := configurationBody(t, "查一下", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("模型被调了 %d 次，期望 1 次", len(requests))
	}
	if !strings.Contains(requests[0].System, "基础人格") || !strings.Contains(requests[0].System, "先查本地文档") {
		t.Fatalf("system 没同时带上人格和追加技能：\n%s", requests[0].System)
	}
	if len(requests[0].Tools) != 1 || requests[0].Tools[0].Name != "read" {
		t.Fatalf("工具 = %+v，期望只有 read", requests[0].Tools)
	}
	reply := decodeSend(t, raw)
	if reply.Configuration == nil || strings.Join(reply.Configuration.Tools, ",") != "read" {
		t.Fatalf("回应工具绑定 = %+v，期望 [read]", reply.Configuration)
	}
}

func TestSendRejectsToolOutsidePersona(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "不该跑到这里。"})
	path, catalog := openTestPersonas(t)
	publishTestPersona(t, catalog, persona.Persona{ID: "narrow", Name: "窄口", Prompt: "只读。"}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "narrow",
		Components: []configuration.Component{{Kind: "tool", ID: "bash"}},
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	body := configurationBody(t, "越界", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("状态码 %d，期望 400：%s", response.StatusCode, raw)
	}
	if !strings.Contains(string(raw), "bash") || !strings.Contains(string(raw), "narrow") {
		t.Fatalf("400 文本定位不到工具或人格：%s", raw)
	}
	if len(fake.requests()) != 0 {
		t.Fatal("工具越界不该调用模型")
	}
}

func TestSendRejectsConflictingPersonaComponents(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "不该跑到这里。"})
	path, catalog := openTestPersonas(t)
	publishTestPersona(t, catalog, persona.Persona{ID: "one", Name: "一", Prompt: "一。"}, 0)
	publishTestPersona(t, catalog, persona.Persona{ID: "two", Name: "二", Prompt: "二。"}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "one",
		Components: []configuration.Component{
			{Kind: "persona", ID: "one", Version: "1"},
			{Kind: "persona", ID: "two", Version: "1"},
		},
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	body := configurationBody(t, "冲突", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusBadRequest {
		t.Fatalf("状态码 %d，期望 400：%s", response.StatusCode, raw)
	}
	if !strings.Contains(string(raw), "persona") {
		t.Fatalf("400 文本没说明人格组件冲突：%s", raw)
	}
}

func TestSendReloadsPersonasPublishedAfterStart(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "新版跑起来了。"})
	path, catalog := openTestPersonas(t)
	publishTestPersona(t, catalog, persona.Persona{ID: "live", Name: "活", Prompt: "第一版提示"}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "live",
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	writer, err := persona.Open(path)
	if err != nil {
		t.Fatalf("发布端开人格库：%v", err)
	}
	if _, err := writer.PublishPersona(persona.Persona{ID: "live", Name: "活", Prompt: "第二版提示"}, 1); err != nil {
		t.Fatalf("发布新版人格：%v", err)
	}

	body := configurationBody(t, "用最新版", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	requests := fake.requests()
	if len(requests) != 1 {
		t.Fatalf("模型被调了 %d 次，期望 1 次", len(requests))
	}
	if !strings.Contains(requests[0].System, "第二版提示") {
		t.Fatalf("send 没在发送前重载人格库：\n%s", requests[0].System)
	}
	reply := decodeSend(t, raw)
	if reply.Configuration == nil || reply.Configuration.PersonaRevision != 2 {
		t.Fatalf("绑定人格版本 = %+v，期望第 2 版", reply.Configuration)
	}
}

func TestSendBrokenPersonaFileIs500(t *testing.T) {
	fake := newFakeModel(t, modelserver.ChatResponse{Text: "不该跑到这里。"})
	path, catalog := openTestPersonas(t)
	publishTestPersona(t, catalog, persona.Persona{ID: "live", Name: "活", Prompt: "提示"}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "live",
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	if err := os.WriteFile(path, []byte("{坏掉的"), 0o600); err != nil {
		t.Fatalf("写坏人格库：%v", err)
	}
	body := configurationBody(t, "坏库", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusInternalServerError {
		t.Fatalf("状态码 %d，期望 500：%s", response.StatusCode, raw)
	}
	if !strings.Contains(string(raw), "人格库") {
		t.Fatalf("500 文本没说是人格库失败：%s", raw)
	}
	if len(fake.requests()) != 0 {
		t.Fatal("人格库重载失败不该调用模型")
	}
}

func TestSubagentPersonaCannotWidenParentTools(t *testing.T) {
	fake := newFakeModel(t,
		modelserver.ChatResponse{ToolCalls: []modelserver.ToolCall{{
			ID: "call-sub", Name: "subagent",
			Arguments: `{"prompt":"跑个命令","persona":"wide"}`,
		}}},
		modelserver.ChatResponse{Text: "收尾。"},
	)
	path, catalog := openTestPersonas(t)
	parentSkill := publishTestSkill(t, catalog, persona.Skill{
		ID: "parent-tools", Name: "父工具", Instructions: "读和派活", Tools: []string{"read", "subagent"},
	})
	wideSkill := publishTestSkill(t, catalog, persona.Skill{
		ID: "wide-tools", Name: "宽工具", Instructions: "跑命令", Tools: []string{"bash"},
	})
	publishTestPersona(t, catalog, persona.Persona{
		ID: "parent", Name: "父", Prompt: "父人格",
		Skills: []persona.SkillRef{{ID: parentSkill.ID, Revision: parentSkill.Revision}},
	}, 0)
	publishTestPersona(t, catalog, persona.Persona{
		ID: "wide", Name: "宽", Prompt: "宽人格",
		Skills: []persona.SkillRef{{ID: wideSkill.ID, Revision: wideSkill.Revision}},
	}, 0)
	configPath, configurationValue, _, digest := seedConfiguration(t, configuration.Revision{
		Provider: "fake", Model: "fake-1", Persona: "parent",
	})
	f := newFixtureWith(t, func(cfg *mcpserver.Config) {
		withModel(fake)(cfg)
		cfg.Provider = ""
		cfg.Model = ""
		cfg.ConfigurationsPath = configPath
		cfg.PersonasPath = path
	}, nil)

	body := configurationBody(t, "派个子代理", "", "", configurationValue.ID, 0, digest)
	response, raw := f.send(t, f.session.ID(), body)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("状态码 %d：%s", response.StatusCode, raw)
	}
	reply := decodeSend(t, raw)
	if len(reply.Executions) != 1 {
		t.Fatalf("执行 = %+v", reply.Executions)
	}
	execution := reply.Executions[0]
	if execution.Tool != "subagent" || execution.Exit == 0 || !strings.Contains(execution.Output, "超出父代理范围") {
		t.Fatalf("子代理越权结果 = %+v", execution)
	}
	if requests := fake.requests(); len(requests) != 2 {
		t.Fatalf("模型调用 %d 次，子代理不该跑起来", len(requests))
	}
	events := f.files(t).Events
	for _, event := range events {
		if event.Type == "spawn" {
			t.Fatalf("越权子代理不该写 spawn 事件：%+v", event)
		}
	}
}
