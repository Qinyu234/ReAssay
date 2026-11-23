package persona

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func testSkill(id string) Skill {
	return Skill{
		ID:           id,
		Name:         "技能 " + id,
		Description:  "测试技能",
		Instructions: "先读再改。",
		Tools:        []string{"read"},
	}
}

func openCatalog(t *testing.T) (*Catalog, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "personas.json")
	catalog, err := Open(path)
	if err != nil {
		t.Fatalf("打开目录失败：%v", err)
	}
	return catalog, path
}

func TestSeedDefaults(t *testing.T) {
	catalog, path := openCatalog(t)
	skills := catalog.ListSkills()
	wantSkills := []string{"change", "delegate", "explore", "plan", "run"}
	if len(skills) != len(wantSkills) {
		t.Fatalf("默认技能数 = %d，期望 %d", len(skills), len(wantSkills))
	}
	for index, id := range wantSkills {
		if skills[index].ID != id {
			t.Fatalf("技能 %d = %q，期望 %q", index, skills[index].ID, id)
		}
		if skills[index].Revision != 1 {
			t.Fatalf("技能 %q 版本 = %d", id, skills[index].Revision)
		}
	}
	personas := catalog.ListPersonas()
	if len(personas) != 3 {
		t.Fatalf("默认人格数 = %d，期望 3", len(personas))
	}
	byID := map[string]Persona{}
	for _, value := range personas {
		byID[value.ID] = value
	}
	if len(byID["general"].Skills) != 5 || len(byID["implement"].Skills) != 5 {
		t.Fatalf("general/implement 应当包含全部技能")
	}
	if len(byID["review"].Skills) != 2 {
		t.Fatalf("review 应当只包含两个技能")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("目录文件不存在：%v", err)
	}
	if info.IsDir() {
		t.Fatal("目录路径应当是文件")
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("重新打开失败：%v", err)
	}
	if len(reopened.ListSkills()) != 5 || len(reopened.ListPersonas()) != 3 {
		t.Fatal("重新打开后默认目录应当保持")
	}
}

func TestPublishRevisionsAreImmutable(t *testing.T) {
	catalog, _ := openCatalog(t)
	created, err := catalog.PublishSkill(testSkill("custom"), 0)
	if err != nil {
		t.Fatalf("创建技能失败：%v", err)
	}
	if created.Revision != 1 {
		t.Fatalf("新技能版本 = %d", created.Revision)
	}
	updated := testSkill("custom")
	updated.Instructions = "新的说明。"
	second, err := catalog.PublishSkill(updated, 1)
	if err != nil {
		t.Fatalf("更新技能失败：%v", err)
	}
	if second.Revision != 2 {
		t.Fatalf("更新后版本 = %d", second.Revision)
	}
	first, err := catalog.Skill("custom", 1)
	if err != nil {
		t.Fatalf("读取旧版本失败：%v", err)
	}
	if first.Instructions != "先读再改。" {
		t.Fatalf("旧版本被改写：%q", first.Instructions)
	}
	latest, err := catalog.Skill("custom", 0)
	if err != nil || latest.Revision != 2 || latest.Instructions != "新的说明。" {
		t.Fatalf("最新版本 = %+v, %v", latest, err)
	}
	if _, err := catalog.PublishSkill(testSkill("custom"), 1); !errors.Is(err, ErrConflict) {
		t.Fatalf("过期 expected 应当冲突，得到 %v", err)
	}
	if _, err := catalog.PublishSkill(testSkill("custom"), 0); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected=0 遇到已有 id 应当冲突，得到 %v", err)
	}
	if _, err := catalog.Skill("custom", 3); !errors.Is(err, ErrNotFound) {
		t.Fatalf("不存在的版本应当 NotFound，得到 %v", err)
	}
}

func TestPublishPersonaRevisions(t *testing.T) {
	catalog, _ := openCatalog(t)
	value := Persona{
		ID:          "custom",
		Name:        "自定义",
		Description: "测试",
		Prompt:      "先确认事实。",
		Skills:      []SkillRef{{ID: "explore", Revision: 1}},
		Revision:    99,
	}
	created, err := catalog.PublishPersona(value, 0)
	if err != nil {
		t.Fatalf("创建人格失败：%v", err)
	}
	if created.Revision != 1 {
		t.Fatalf("创建时应当忽略输入版本，得到 %d", created.Revision)
	}
	value.Prompt = "先确认事实，再动手。"
	second, err := catalog.PublishPersona(value, 1)
	if err != nil {
		t.Fatalf("更新人格失败：%v", err)
	}
	if second.Revision != 2 {
		t.Fatalf("更新后版本 = %d", second.Revision)
	}
	old, err := catalog.Persona("custom", 1)
	if err != nil || old.Prompt != "先确认事实。" {
		t.Fatalf("旧人格版本 = %+v, %v", old, err)
	}
}

func TestResolveOrderDedupeAndDigest(t *testing.T) {
	catalog, _ := openCatalog(t)
	first := testSkill("alpha")
	first.Tools = []string{"read", "bash"}
	first.Instructions = "甲"
	if _, err := catalog.PublishSkill(first, 0); err != nil {
		t.Fatalf("创建 alpha 失败：%v", err)
	}
	second := testSkill("beta")
	second.Tools = []string{"bash", "todo"}
	second.Instructions = "乙"
	if _, err := catalog.PublishSkill(second, 0); err != nil {
		t.Fatalf("创建 beta 失败：%v", err)
	}
	persona := Persona{
		ID:          "custom",
		Name:        "自定义",
		Description: "测试",
		Prompt:      "提示",
		Skills: []SkillRef{
			{ID: "alpha", Revision: 1},
			{ID: "beta", Revision: 0},
		},
	}
	if _, err := catalog.PublishPersona(persona, 0); err != nil {
		t.Fatalf("创建人格失败：%v", err)
	}
	resolved, err := catalog.Resolve("custom", 0, []SkillRef{
		{ID: "beta", Revision: 1},
		{ID: "alpha", Revision: 1},
	})
	if err != nil {
		t.Fatalf("解析失败：%v", err)
	}
	if resolved.PersonaID != "custom" || resolved.PersonaRevision != 1 || resolved.Prompt != "提示" {
		t.Fatalf("人格信息 = %+v", resolved)
	}
	if len(resolved.Skills) != 2 || resolved.Skills[0].ID != "alpha" || resolved.Skills[1].ID != "beta" {
		t.Fatalf("技能顺序 = %+v", resolved.Skills)
	}
	if len(resolved.Instructions) != 2 || resolved.Instructions[0] != "甲" || resolved.Instructions[1] != "乙" {
		t.Fatalf("技能说明顺序 = %+v", resolved.Instructions)
	}
	wantTools := []string{"read", "bash", "todo"}
	if len(resolved.Tools) != len(wantTools) {
		t.Fatalf("工具 = %+v", resolved.Tools)
	}
	for index, tool := range wantTools {
		if resolved.Tools[index] != tool {
			t.Fatalf("工具 %d = %q，期望 %q", index, resolved.Tools[index], tool)
		}
	}
	if len(resolved.Digest) != 64 {
		t.Fatalf("摘要长度 = %d", len(resolved.Digest))
	}
	if _, err := hex.DecodeString(resolved.Digest); err != nil {
		t.Fatalf("摘要不是十六进制：%v", err)
	}
	again, err := catalog.Resolve("custom", 1, []SkillRef{{ID: "beta"}, {ID: "alpha"}})
	if err != nil {
		t.Fatalf("再次解析失败：%v", err)
	}
	if again.Digest != resolved.Digest {
		t.Fatalf("同样的解析应当得到同样的摘要：%s vs %s", again.Digest, resolved.Digest)
	}
	changed := persona
	changed.Prompt = "改过的提示"
	if _, err := catalog.PublishPersona(changed, 1); err != nil {
		t.Fatalf("更新人格失败：%v", err)
	}
	changedResolved, err := catalog.Resolve("custom", 2, nil)
	if err != nil {
		t.Fatalf("解析新版本失败：%v", err)
	}
	if changedResolved.Digest == resolved.Digest {
		t.Fatal("提示词变化后摘要应当变化")
	}
}

func TestUnknownAndInvalid(t *testing.T) {
	catalog, _ := openCatalog(t)
	if _, err := catalog.Persona("missing", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("未知人格 = %v", err)
	}
	if _, err := catalog.Skill("missing", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("未知技能 = %v", err)
	}
	if _, err := catalog.Persona("Bad", 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("非法 id = %v", err)
	}
	if _, err := catalog.PublishSkill(Skill{ID: "ok", Name: "", Instructions: "x"}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("缺名字 = %v", err)
	}
	if _, err := catalog.PublishSkill(Skill{ID: "ok", Name: "x", Instructions: ""}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("缺说明 = %v", err)
	}
	if _, err := catalog.PublishPersona(Persona{ID: "ok", Name: "x"}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("缺提示词 = %v", err)
	}
	if _, err := catalog.PublishPersona(Persona{ID: "ok", Name: "x", Prompt: "y", Skills: []SkillRef{{ID: "BAD"}}}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("非法技能引用 = %v", err)
	}
	if _, err := catalog.Resolve("general", 0, []SkillRef{{ID: "missing"}}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("解析未知技能 = %v", err)
	}
}

func TestConcurrentPublishKeepsOneWinner(t *testing.T) {
	catalog, _ := openCatalog(t)
	if _, err := catalog.PublishSkill(testSkill("race"), 0); err != nil {
		t.Fatalf("创建技能失败：%v", err)
	}
	const workers = 24
	var wg sync.WaitGroup
	results := make(chan error, workers)
	for index := 0; index < workers; index++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			value := testSkill("race")
			value.Description = "并发版本"
			_, err := catalog.PublishSkill(value, 1)
			results <- err
		}(index)
	}
	wg.Wait()
	close(results)
	winners := 0
	conflicts := 0
	for err := range results {
		switch {
		case err == nil:
			winners++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatalf("未预期的错误：%v", err)
		}
	}
	if winners != 1 || conflicts != workers-1 {
		t.Fatalf("成功 %d 次，冲突 %d 次", winners, conflicts)
	}
	latest, err := catalog.Skill("race", 0)
	if err != nil || latest.Revision != 2 {
		t.Fatalf("最新版本 = %+v, %v", latest, err)
	}
	if _, err := catalog.Skill("race", 3); !errors.Is(err, ErrNotFound) {
		t.Fatalf("不应出现版本 3：%v", err)
	}
}

func TestPersistenceAcrossOpen(t *testing.T) {
	catalog, path := openCatalog(t)
	value := testSkill("persisted")
	value.Tools = []string{"read", "edit"}
	if _, err := catalog.PublishSkill(value, 0); err != nil {
		t.Fatalf("创建失败：%v", err)
	}
	reopened, err := Open(path)
	if err != nil {
		t.Fatalf("重新打开失败：%v", err)
	}
	loaded, err := reopened.Skill("persisted", 0)
	if err != nil {
		t.Fatalf("读取失败：%v", err)
	}
	if loaded.Revision != 1 || len(loaded.Tools) != 2 || loaded.Tools[1] != "edit" {
		t.Fatalf("持久化内容 = %+v", loaded)
	}
}

func TestOpenRejectsBrokenFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "personas.json")
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatalf("写坏文件失败：%v", err)
	}
	if _, err := Open(path); err == nil {
		t.Fatal("坏 JSON 应当报错")
	}
}

func TestReloadSeesAnotherCatalogPublish(t *testing.T) {
	catalog, path := openCatalog(t)
	writer, err := Open(path)
	if err != nil {
		t.Fatalf("第二次打开失败：%v", err)
	}
	published, err := writer.PublishPersona(Persona{ID: "fresh", Name: "新人格", Prompt: "新提示"}, 0)
	if err != nil {
		t.Fatalf("发布新人格：%v", err)
	}
	if _, err := catalog.Persona("fresh", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("重载前不该看到新人格，得到 %v", err)
	}
	if err := catalog.Reload(); err != nil {
		t.Fatalf("重载失败：%v", err)
	}
	got, err := catalog.Persona("fresh", 0)
	if err != nil {
		t.Fatalf("重载后读不到新人格：%v", err)
	}
	if got.Revision != published.Revision || got.Prompt != "新提示" {
		t.Fatalf("重载后人格 = %+v，期望 %+v", got, published)
	}
}

func TestReloadSeesDirectFileEdit(t *testing.T) {
	catalog, path := openCatalog(t)
	changed := Persona{ID: "general", Name: "通用", Prompt: "直接改过的提示", Revision: 2}
	raw := storedCatalog{Version: storageVersion, Personas: []personaRecord{{
		ID: "general",
		Revisions: []Persona{
			{ID: "general", Name: "通用", Prompt: "旧提示", Revision: 1},
			changed,
		},
	}}}
	encoded, err := json.Marshal(raw)
	if err != nil {
		t.Fatalf("编码目录：%v", err)
	}
	if err := os.WriteFile(path, encoded, 0o600); err != nil {
		t.Fatalf("直接写目录：%v", err)
	}
	if err := catalog.Reload(); err != nil {
		t.Fatalf("重载失败：%v", err)
	}
	got, err := catalog.Persona("general", 0)
	if err != nil {
		t.Fatalf("重载后读不到人格：%v", err)
	}
	if got.Revision != 2 || got.Prompt != "直接改过的提示" {
		t.Fatalf("重载后人格 = %+v", got)
	}
	if _, err := catalog.Persona("review", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("整体替换后旧人格该消失，得到 %v", err)
	}
}

func TestReloadKeepsOldStateOnBrokenFile(t *testing.T) {
	catalog, path := openCatalog(t)
	if err := os.WriteFile(path, []byte("{坏掉的"), 0o600); err != nil {
		t.Fatalf("写坏文件：%v", err)
	}
	if err := catalog.Reload(); err == nil {
		t.Fatal("坏文件重载应当报错")
	}
	got, err := catalog.Persona("general", 0)
	if err != nil {
		t.Fatalf("重载失败后旧数据不可用：%v", err)
	}
	if got.Prompt == "" {
		t.Fatalf("旧人格内容为空：%+v", got)
	}
	if err := os.Remove(path); err != nil {
		t.Fatalf("删目录文件：%v", err)
	}
	if err := catalog.Reload(); err != nil {
		t.Fatalf("缺失文件重载应当清空而不是报错：%v", err)
	}
	if len(catalog.ListPersonas()) != 0 || len(catalog.ListSkills()) != 0 {
		t.Fatalf("缺失文件后目录应为空：%+v / %+v", catalog.ListPersonas(), catalog.ListSkills())
	}
}

func TestPublishPersonaValidatesSkillRefs(t *testing.T) {
	catalog, _ := openCatalog(t)
	if _, err := catalog.PublishPersona(Persona{
		ID: "bad", Name: "坏", Prompt: "坏。", Skills: []SkillRef{{ID: "missing", Revision: 0}},
	}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("不存在的技能应当 ErrInvalid，得到 %v", err)
	}
	if _, err := catalog.PublishPersona(Persona{
		ID: "bad", Name: "坏", Prompt: "坏。", Skills: []SkillRef{{ID: "explore", Revision: 99}},
	}, 0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("超出范围的技能版本应当 ErrInvalid，得到 %v", err)
	}
	if _, err := catalog.Persona("bad", 0); !errors.Is(err, ErrNotFound) {
		t.Fatalf("校验失败不该留下人格，得到 %v", err)
	}
	latest, err := catalog.PublishPersona(Persona{
		ID: "good", Name: "好", Prompt: "好。", Skills: []SkillRef{{ID: "explore", Revision: 0}},
	}, 0)
	if err != nil {
		t.Fatalf("revision=0 应当接受最新技能版本：%v", err)
	}
	resolved, err := catalog.Resolve("good", 0, nil)
	if err != nil {
		t.Fatalf("解析新人格：%v", err)
	}
	if len(resolved.Skills) != 1 || resolved.Skills[0].ID != "explore" {
		t.Fatalf("解析出的技能 = %+v", resolved.Skills)
	}
	second, err := catalog.PublishPersona(Persona{ID: "good", Name: "好", Prompt: "好二。"}, latest.Revision)
	if err != nil || second.Revision != 2 {
		t.Fatalf("更新人格 = %+v, %v", second, err)
	}
	if _, err := catalog.PublishPersona(Persona{
		ID: "good", Name: "好", Prompt: "好三。", Skills: []SkillRef{{ID: "explore", Revision: 99}},
	}, 2); !errors.Is(err, ErrInvalid) {
		t.Fatalf("更新时越界技能版本应当 ErrInvalid，得到 %v", err)
	}
}
