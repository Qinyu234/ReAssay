package host

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"reassay/persona"
	"reassay/world"
)

func TestPersonaCatalogRead(t *testing.T) {
	server, root := newTestServer(t)
	handler := server.Handler()

	rec := get(t, handler, "/api/personas")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/personas status = %d: %s", rec.Code, rec.Body.String())
	}
	var list personasResponse
	decodeJSON(t, rec, &list)
	if len(list.Personas) != 3 {
		t.Fatalf("personas = %d，想要 3", len(list.Personas))
	}
	if first := list.Personas[0]; first.ID != "general" || first.Name != "通用" || first.Revision != 1 || len(first.Skills) != 5 {
		t.Errorf("第一项 = %+v", first)
	}

	rec = get(t, handler, "/api/personas/general")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/personas/general status = %d: %s", rec.Code, rec.Body.String())
	}
	var detail personaDetailResponse
	decodeJSON(t, rec, &detail)
	if detail.Persona.ID != "general" || detail.Persona.Revision != 1 || detail.Persona.Prompt == "" {
		t.Errorf("persona = %+v", detail.Persona)
	}
	if len(detail.Skills) != 5 {
		t.Fatalf("展开 skills = %d，想要 5", len(detail.Skills))
	}
	if detail.Skills[0].Instructions == "" {
		t.Error("展开 skill 缺 instructions")
	}
	wantTools := []string{"bash", "edit", "read", "subagent", "todo", "write"}
	if len(detail.Tools) != len(wantTools) {
		t.Fatalf("tools = %v，想要 %v", detail.Tools, wantTools)
	}
	for index, tool := range wantTools {
		if detail.Tools[index] != tool {
			t.Errorf("tools[%d] = %q，想要 %q", index, detail.Tools[index], tool)
		}
	}

	rec = get(t, handler, "/api/personas/general?revision=1")
	if rec.Code != http.StatusOK {
		t.Errorf("显式 revision=1 status = %d", rec.Code)
	}
	rec = get(t, handler, "/api/personas/general?revision=9")
	if rec.Code != http.StatusNotFound {
		t.Errorf("revision=9 status = %d，想要 404", rec.Code)
	}
	rec = get(t, handler, "/api/personas/general?revision=x")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("revision=x status = %d，想要 400", rec.Code)
	}
	rec = get(t, handler, "/api/personas/nope")
	if rec.Code != http.StatusNotFound {
		t.Errorf("未知 persona status = %d，想要 404", rec.Code)
	}

	rec = get(t, handler, "/api/skills")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/skills status = %d: %s", rec.Code, rec.Body.String())
	}
	var skills skillsResponse
	decodeJSON(t, rec, &skills)
	if len(skills.Skills) != 5 {
		t.Fatalf("skills = %d，想要 5", len(skills.Skills))
	}
	if skills.Skills[0].ID != "change" {
		t.Errorf("skills 未按 id 排序: %+v", skills.Skills)
	}

	rec = get(t, handler, "/api/skills/explore")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/skills/explore status = %d: %s", rec.Code, rec.Body.String())
	}
	var single skillPublishResponse
	decodeJSON(t, rec, &single)
	if single.Skill.ID != "explore" || single.Skill.Revision != 1 || single.Skill.Instructions == "" {
		t.Errorf("skill = %+v", single.Skill)
	}
	if len(single.Skill.Tools) != 1 || single.Skill.Tools[0] != "read" {
		t.Errorf("skill tools = %v", single.Skill.Tools)
	}

	catalog, err := persona.Open(filepath.Join(root, world.StateDir, "personas.json"))
	if err != nil {
		t.Fatalf("打开目录: %v", err)
	}
	value, err := catalog.Skill("explore", 1)
	if err != nil {
		t.Fatalf("读 skill: %v", err)
	}
	value.Description = "第二版"
	if _, err := catalog.PublishSkill(value, 1); err != nil {
		t.Fatalf("发布 skill: %v", err)
	}

	rec = get(t, handler, "/api/skills/explore")
	decodeJSON(t, rec, &single)
	if single.Skill.Revision != 2 || single.Skill.Description != "第二版" {
		t.Errorf("最新 skill = %+v", single.Skill)
	}
	rec = get(t, handler, "/api/skills/explore?revision=1")
	decodeJSON(t, rec, &single)
	if single.Skill.Revision != 1 || single.Skill.Description == "第二版" {
		t.Errorf("revision=1 skill = %+v", single.Skill)
	}
	rec = get(t, handler, "/api/skills/explore?revision=9")
	if rec.Code != http.StatusNotFound {
		t.Errorf("skill revision=9 status = %d，想要 404", rec.Code)
	}
	rec = get(t, handler, "/api/skills/explore?revision=-1")
	if rec.Code != http.StatusBadRequest {
		t.Errorf("skill revision=-1 status = %d，想要 400", rec.Code)
	}
	rec = get(t, handler, "/api/skills/nope")
	if rec.Code != http.StatusNotFound {
		t.Errorf("未知 skill status = %d，想要 404", rec.Code)
	}
}

func TestPersonaCatalogReload(t *testing.T) {
	server, root := newTestServer(t)
	handler := server.Handler()

	if rec := get(t, handler, "/api/personas"); rec.Code != http.StatusOK {
		t.Fatalf("初始 GET status = %d: %s", rec.Code, rec.Body.String())
	}
	path := filepath.Join(root, world.StateDir, "personas.json")

	external, err := persona.Open(path)
	if err != nil {
		t.Fatalf("外部打开目录: %v", err)
	}
	skill, err := external.Skill("explore", 1)
	if err != nil {
		t.Fatalf("外部读 skill: %v", err)
	}
	skill.Description = "外部改盘"
	if _, err := external.PublishSkill(skill, 1); err != nil {
		t.Fatalf("外部发布 skill: %v", err)
	}

	rec := get(t, handler, "/api/skills/explore")
	if rec.Code != http.StatusOK {
		t.Fatalf("改盘后 GET status = %d: %s", rec.Code, rec.Body.String())
	}
	var single skillPublishResponse
	decodeJSON(t, rec, &single)
	if single.Skill.Revision != 2 || single.Skill.Description != "外部改盘" {
		t.Errorf("host 未看到外部发布: %+v", single.Skill)
	}

	created := `{"id":"cas","name":"初始","prompt":"p","skills":[]}`
	rec = configurationRequest(t, handler, http.MethodPost, "/api/personas", created, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建 persona status = %d: %s", rec.Code, rec.Body.String())
	}
	freshExternal, err := persona.Open(path)
	if err != nil {
		t.Fatalf("重新打开目录: %v", err)
	}
	if _, err := freshExternal.PublishPersona(persona.Persona{
		ID: "cas", Name: "外部", Prompt: "p", Skills: []persona.SkillRef{},
	}, 1); err != nil {
		t.Fatalf("外部发布 persona: %v", err)
	}

	stale := `{"name":"host","prompt":"p","skills":[],"expected":1}`
	rec = configurationRequest(t, handler, http.MethodPost, "/api/personas/cas/revisions", stale, true)
	if rec.Code != http.StatusConflict {
		t.Errorf("陈旧 expected 应 409，实际 %d: %s", rec.Code, rec.Body.String())
	}

	fresh := `{"name":"host","prompt":"p","skills":[],"expected":2}`
	rec = configurationRequest(t, handler, http.MethodPost, "/api/personas/cas/revisions", fresh, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("最新 expected 发布 status = %d: %s", rec.Code, rec.Body.String())
	}
	var published personaPublishResponse
	decodeJSON(t, rec, &published)
	if published.Persona.Revision != 3 {
		t.Errorf("发布 revision = %d，想要 3", published.Persona.Revision)
	}
}

func TestPersonaCatalogReloadFailure(t *testing.T) {
	server, root := newTestServer(t)
	handler := server.Handler()

	if rec := get(t, handler, "/api/personas"); rec.Code != http.StatusOK {
		t.Fatalf("初始 GET status = %d: %s", rec.Code, rec.Body.String())
	}
	path := filepath.Join(root, world.StateDir, "personas.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatalf("破坏目录文件: %v", err)
	}

	rec := get(t, handler, "/api/personas")
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("损坏后 GET status = %d，想要 500: %s", rec.Code, rec.Body.String())
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/skills", `{"id":"new","name":"x","instructions":"y","tools":["read"]}`, true)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("损坏后 POST status = %d，想要 500: %s", rec.Code, rec.Body.String())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("读回目录文件: %v", err)
	}
	if string(raw) != "{" {
		t.Errorf("POST 不应写盘，文件变成 %q", string(raw))
	}
}

func TestPersonaCatalogWrite(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()

	body := `{"id":"custom","name":"自定义","description":"测试","prompt":"先读后写","skills":[{"id":"explore","revision":1}]}`
	rec := configurationRequest(t, handler, http.MethodPost, "/api/personas", body, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建 persona status = %d: %s", rec.Code, rec.Body.String())
	}
	var created personaPublishResponse
	decodeJSON(t, rec, &created)
	if created.Persona.ID != "custom" || created.Persona.Revision != 1 || len(created.Persona.Skills) != 1 {
		t.Errorf("创建的 persona = %+v", created.Persona)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/personas", body, true)
	if rec.Code != http.StatusConflict {
		t.Errorf("重复创建 persona status = %d，想要 409: %s", rec.Code, rec.Body.String())
	}

	update := `{"id":"ignored","name":"自定义","description":"v2","prompt":"先读后写再验证","skills":[{"id":"explore","revision":1}],"expected":1}`
	rec = configurationRequest(t, handler, http.MethodPost, "/api/personas/custom/revisions", update, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("发布 persona status = %d: %s", rec.Code, rec.Body.String())
	}
	var published personaPublishResponse
	decodeJSON(t, rec, &published)
	if published.Persona.ID != "custom" || published.Persona.Revision != 2 || published.Persona.Description != "v2" {
		t.Errorf("发布的 persona = %+v", published.Persona)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/personas/custom/revisions", update, true)
	if rec.Code != http.StatusConflict {
		t.Errorf("陈旧 expected persona status = %d，想要 409", rec.Code)
	}

	noExpected := `{"name":"x","prompt":"p","skills":[]}`
	rec = configurationRequest(t, handler, http.MethodPost, "/api/personas/custom/revisions", noExpected, true)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("缺 expected persona status = %d，想要 400", rec.Code)
	}

	unknownSkill := `{"id":"badskill","name":"x","prompt":"p","skills":[{"id":"nope","revision":1}]}`
	rec = configurationRequest(t, handler, http.MethodPost, "/api/personas", unknownSkill, true)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("未知 skill persona status = %d，想要 400: %s", rec.Code, rec.Body.String())
	}

	nonzero := `{"id":"nonzero","name":"x","prompt":"p","skills":[],"expected":1}`
	rec = configurationRequest(t, handler, http.MethodPost, "/api/personas", nonzero, true)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("创建带 expected persona status = %d，想要 400", rec.Code)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/personas", body, false)
	if rec.Code != http.StatusForbidden {
		t.Errorf("无 X-Reassay persona status = %d，想要 403", rec.Code)
	}
}

func TestSkillCatalogWrite(t *testing.T) {
	server, _ := newTestServer(t)
	handler := server.Handler()

	body := `{"id":"inspect","name":"检查","description":"核对细节","instructions":"逐项核对","tools":["read","bash"]}`
	rec := configurationRequest(t, handler, http.MethodPost, "/api/skills", body, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("创建 skill status = %d: %s", rec.Code, rec.Body.String())
	}
	var created skillPublishResponse
	decodeJSON(t, rec, &created)
	if created.Skill.ID != "inspect" || created.Skill.Revision != 1 || len(created.Skill.Tools) != 2 {
		t.Errorf("创建的 skill = %+v", created.Skill)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/skills", body, true)
	if rec.Code != http.StatusConflict {
		t.Errorf("重复创建 skill status = %d，想要 409", rec.Code)
	}

	update := `{"id":"ignored","name":"检查","description":"v2","instructions":"逐项核对并记录","tools":["read"],"expected":1}`
	rec = configurationRequest(t, handler, http.MethodPost, "/api/skills/inspect/revisions", update, true)
	if rec.Code != http.StatusCreated {
		t.Fatalf("发布 skill status = %d: %s", rec.Code, rec.Body.String())
	}
	var published skillPublishResponse
	decodeJSON(t, rec, &published)
	if published.Skill.ID != "inspect" || published.Skill.Revision != 2 || published.Skill.Description != "v2" {
		t.Errorf("发布的 skill = %+v", published.Skill)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/skills/inspect/revisions", update, true)
	if rec.Code != http.StatusConflict {
		t.Errorf("陈旧 expected skill status = %d，想要 409", rec.Code)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/skills/inspect/revisions", `{"name":"x","instructions":"y","tools":[]}`, true)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("缺 expected skill status = %d，想要 400", rec.Code)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/skills", `{"id":"nonzero","name":"x","instructions":"y","tools":[],"expected":2}`, true)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("创建带 expected skill status = %d，想要 400", rec.Code)
	}

	rec = configurationRequest(t, handler, http.MethodPost, "/api/skills", body, false)
	if rec.Code != http.StatusForbidden {
		t.Errorf("无 X-Reassay skill status = %d，想要 403", rec.Code)
	}
}
