package persona

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

const DefaultPath = ".reassay/personas.json"

const storageVersion = 1

var (
	ErrNotFound = errors.New("persona: 找不到")
	ErrConflict = errors.New("persona: 版本冲突")
	ErrInvalid  = errors.New("persona: 内容不合法")
)

var idPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

type SkillRef struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
}

type Skill struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Instructions string   `json:"instructions"`
	Tools        []string `json:"tools"`
	Revision     int64    `json:"revision"`
}

type Persona struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Prompt      string     `json:"prompt"`
	Skills      []SkillRef `json:"skills"`
	Revision    int64      `json:"revision"`
}

type ResolvedSkill struct {
	ID           string   `json:"id"`
	Revision     int64    `json:"revision"`
	Instructions string   `json:"instructions"`
	Tools        []string `json:"tools"`
}

type Resolved struct {
	PersonaID       string          `json:"persona_id"`
	PersonaRevision int64           `json:"persona_revision"`
	Prompt          string          `json:"prompt"`
	Skills          []ResolvedSkill `json:"skills"`
	Instructions    []string        `json:"instructions"`
	Tools           []string        `json:"tools"`
	Digest          string          `json:"digest"`
}

type Catalog struct {
	mu       sync.RWMutex
	path     string
	skills   map[string][]Skill
	personas map[string][]Persona
}

type skillRecord struct {
	ID        string  `json:"id"`
	Revisions []Skill `json:"revisions"`
}

type personaRecord struct {
	ID        string    `json:"id"`
	Revisions []Persona `json:"revisions"`
}

type storedCatalog struct {
	Version  int             `json:"version"`
	Skills   []skillRecord   `json:"skills"`
	Personas []personaRecord `json:"personas"`
}

func Open(path string) (*Catalog, error) {
	if strings.TrimSpace(path) == "" {
		path = DefaultPath
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("persona: 解析路径失败：%w", err)
	}
	if err := os.MkdirAll(filepath.Dir(absolute), 0o700); err != nil {
		return nil, fmt.Errorf("persona: 创建目录失败：%w", err)
	}
	catalog := &Catalog{
		path:     absolute,
		skills:   make(map[string][]Skill),
		personas: make(map[string][]Persona),
	}
	raw, err := os.ReadFile(absolute)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("persona: 读目录文件失败：%w", err)
	}
	if errors.Is(err, os.ErrNotExist) || len(bytes.TrimSpace(raw)) == 0 {
		catalog.seed()
		if err := catalog.saveLocked(); err != nil {
			return nil, err
		}
		return catalog, nil
	}
	if err := os.Chmod(absolute, 0o600); err != nil {
		return nil, fmt.Errorf("persona: 设置目录文件权限失败：%w", err)
	}
	var stored storedCatalog
	if err := json.Unmarshal(raw, &stored); err != nil {
		return nil, fmt.Errorf("persona: 目录文件不是合法 JSON：%w", err)
	}
	if stored.Version > storageVersion {
		return nil, fmt.Errorf("%w: 不认识的目录版本 %d", ErrInvalid, stored.Version)
	}
	if err := catalog.load(stored); err != nil {
		return nil, err
	}
	return catalog, nil
}

func (c *Catalog) Reload() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	raw, err := os.ReadFile(c.path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("persona: 读目录文件失败：%w", err)
	}
	fresh := &Catalog{
		path:     c.path,
		skills:   make(map[string][]Skill),
		personas: make(map[string][]Persona),
	}
	if errors.Is(err, os.ErrNotExist) || len(bytes.TrimSpace(raw)) == 0 {
		c.skills = fresh.skills
		c.personas = fresh.personas
		return nil
	}
	var stored storedCatalog
	if err := json.Unmarshal(raw, &stored); err != nil {
		return fmt.Errorf("persona: 目录文件不是合法 JSON：%w", err)
	}
	if stored.Version > storageVersion {
		return fmt.Errorf("%w: 不认识的目录版本 %d", ErrInvalid, stored.Version)
	}
	if err := fresh.load(stored); err != nil {
		return err
	}
	c.skills = fresh.skills
	c.personas = fresh.personas
	return nil
}

func (c *Catalog) load(stored storedCatalog) error {
	for _, record := range stored.Skills {
		if !validID(record.ID) {
			return fmt.Errorf("%w: 技能 id %q", ErrInvalid, record.ID)
		}
		if len(record.Revisions) == 0 {
			return fmt.Errorf("%w: 技能 %q 没有版本", ErrInvalid, record.ID)
		}
		if _, exists := c.skills[record.ID]; exists {
			return fmt.Errorf("%w: 技能 %q 重复", ErrInvalid, record.ID)
		}
		revisions := make([]Skill, len(record.Revisions))
		for index, skill := range record.Revisions {
			if skill.ID != record.ID {
				return fmt.Errorf("%w: 技能记录 %q 里混入了 %q", ErrInvalid, record.ID, skill.ID)
			}
			if skill.Revision != int64(index+1) {
				return fmt.Errorf("%w: 技能 %q 的版本不连续", ErrInvalid, record.ID)
			}
			if err := validateSkill(skill); err != nil {
				return err
			}
			revisions[index] = cloneSkill(skill)
		}
		c.skills[record.ID] = revisions
	}
	for _, record := range stored.Personas {
		if !validID(record.ID) {
			return fmt.Errorf("%w: 人格 id %q", ErrInvalid, record.ID)
		}
		if len(record.Revisions) == 0 {
			return fmt.Errorf("%w: 人格 %q 没有版本", ErrInvalid, record.ID)
		}
		if _, exists := c.personas[record.ID]; exists {
			return fmt.Errorf("%w: 人格 %q 重复", ErrInvalid, record.ID)
		}
		revisions := make([]Persona, len(record.Revisions))
		for index, value := range record.Revisions {
			if value.ID != record.ID {
				return fmt.Errorf("%w: 人格记录 %q 里混入了 %q", ErrInvalid, record.ID, value.ID)
			}
			if value.Revision != int64(index+1) {
				return fmt.Errorf("%w: 人格 %q 的版本不连续", ErrInvalid, record.ID)
			}
			if err := validatePersona(value); err != nil {
				return err
			}
			revisions[index] = clonePersona(value)
		}
		c.personas[record.ID] = revisions
	}
	return nil
}

func (c *Catalog) seed() {
	c.skills = map[string][]Skill{
		"explore": {{
			ID:           "explore",
			Name:         "探索",
			Description:  "先读懂代码与上下文",
			Instructions: "先用读取工具看清现状，确认事实后再下结论；不要靠猜测修改。",
			Tools:        []string{"read"},
			Revision:     1,
		}},
		"change": {{
			ID:           "change",
			Name:         "修改",
			Description:  "小步、完整地改代码",
			Instructions: "修改要小且完整；改完检查调用点与测试，避免留下半成品。",
			Tools:        []string{"read", "write", "edit"},
			Revision:     1,
		}},
		"run": {{
			ID:           "run",
			Name:         "运行",
			Description:  "执行命令并核对结果",
			Instructions: "运行必要命令验证改动；命令要可复现，失败时先读错误再重试。",
			Tools:        []string{"bash"},
			Revision:     1,
		}},
		"plan": {{
			ID:           "plan",
			Name:         "计划",
			Description:  "拆解并跟踪待办",
			Instructions: "把工作拆成可核对的步骤，随进展更新待办，不遗漏收尾。",
			Tools:        []string{"todo"},
			Revision:     1,
		}},
		"delegate": {{
			ID:           "delegate",
			Name:         "分派",
			Description:  "把独立子任务交出去",
			Instructions: "独立子任务可以并行分派；给清输入、约束与验收标准。",
			Tools:        []string{"subagent"},
			Revision:     1,
		}},
	}
	c.personas = map[string][]Persona{
		"general": {{
			ID:          "general",
			Name:        "通用",
			Description: "日常开发与排查",
			Prompt:      "你是严谨的编程助手。先读后写，小步修改，每次改动后运行相关测试，最后用中文简要说明改了什么、验证过什么。",
			Skills: []SkillRef{
				{ID: "explore", Revision: 1},
				{ID: "change", Revision: 1},
				{ID: "run", Revision: 1},
				{ID: "plan", Revision: 1},
				{ID: "delegate", Revision: 1},
			},
			Revision: 1,
		}},
		"review": {{
			ID:          "review",
			Name:        "审查",
			Description: "只读审查正确性与测试缺口",
			Prompt:      "你负责审查。只读代码，先找正确性问题，再查边界与测试缺口；每条结论给出文件位置和可复现依据。",
			Skills: []SkillRef{
				{ID: "explore", Revision: 1},
				{ID: "plan", Revision: 1},
			},
			Revision: 1,
		}},
		"implement": {{
			ID:          "implement",
			Name:        "实现",
			Description: "按约束完成实现并验证",
			Prompt:      "你负责实现。先确认接口与约束，再动手修改；保持改动最小，补齐测试，最后报告命令与结果。",
			Skills: []SkillRef{
				{ID: "explore", Revision: 1},
				{ID: "change", Revision: 1},
				{ID: "run", Revision: 1},
				{ID: "plan", Revision: 1},
				{ID: "delegate", Revision: 1},
			},
			Revision: 1,
		}},
	}
}

func (c *Catalog) ListPersonas() []Persona {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Persona, 0, len(c.personas))
	for _, revisions := range c.personas {
		out = append(out, clonePersona(revisions[len(revisions)-1]))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (c *Catalog) ListSkills() []Skill {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Skill, 0, len(c.skills))
	for _, revisions := range c.skills {
		out = append(out, cloneSkill(revisions[len(revisions)-1]))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (c *Catalog) Persona(id string, revision int64) (Persona, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.personaLocked(id, revision)
}

func (c *Catalog) personaLocked(id string, revision int64) (Persona, error) {
	if !validID(id) {
		return Persona{}, fmt.Errorf("%w: 人格 id %q", ErrInvalid, id)
	}
	if revision < 0 {
		return Persona{}, fmt.Errorf("%w: 版本不能为负", ErrInvalid)
	}
	revisions, ok := c.personas[id]
	if !ok {
		return Persona{}, fmt.Errorf("%w: 人格 %q", ErrNotFound, id)
	}
	if revision == 0 {
		revision = int64(len(revisions))
	}
	if revision > int64(len(revisions)) {
		return Persona{}, fmt.Errorf("%w: 人格 %q 的版本 %d", ErrNotFound, id, revision)
	}
	return clonePersona(revisions[revision-1]), nil
}

func (c *Catalog) Skill(id string, revision int64) (Skill, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.skillLocked(id, revision)
}

func (c *Catalog) skillLocked(id string, revision int64) (Skill, error) {
	if !validID(id) {
		return Skill{}, fmt.Errorf("%w: 技能 id %q", ErrInvalid, id)
	}
	if revision < 0 {
		return Skill{}, fmt.Errorf("%w: 版本不能为负", ErrInvalid)
	}
	revisions, ok := c.skills[id]
	if !ok {
		return Skill{}, fmt.Errorf("%w: 技能 %q", ErrNotFound, id)
	}
	if revision == 0 {
		revision = int64(len(revisions))
	}
	if revision > int64(len(revisions)) {
		return Skill{}, fmt.Errorf("%w: 技能 %q 的版本 %d", ErrNotFound, id, revision)
	}
	return cloneSkill(revisions[revision-1]), nil
}

func (c *Catalog) PublishSkill(skill Skill, expected int64) (Skill, error) {
	if err := validateSkill(skill); err != nil {
		return Skill{}, err
	}
	if expected < 0 {
		return Skill{}, fmt.Errorf("%w: expected 不能为负", ErrInvalid)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	revisions := c.skills[skill.ID]
	if expected == 0 {
		if len(revisions) > 0 {
			return Skill{}, fmt.Errorf("%w: 技能 %q 已存在", ErrConflict, skill.ID)
		}
		next := cloneSkill(skill)
		next.Revision = 1
		c.skills[skill.ID] = []Skill{next}
		if err := c.saveLocked(); err != nil {
			delete(c.skills, skill.ID)
			return Skill{}, err
		}
		return cloneSkill(next), nil
	}
	if int64(len(revisions)) != expected {
		return Skill{}, fmt.Errorf("%w: 技能 %q 最新版本是 %d，不是 %d", ErrConflict, skill.ID, len(revisions), expected)
	}
	next := cloneSkill(skill)
	next.Revision = expected + 1
	c.skills[skill.ID] = append(revisions, next)
	if err := c.saveLocked(); err != nil {
		c.skills[skill.ID] = revisions
		return Skill{}, err
	}
	return cloneSkill(next), nil
}

func (c *Catalog) PublishPersona(value Persona, expected int64) (Persona, error) {
	if err := validatePersona(value); err != nil {
		return Persona{}, err
	}
	if expected < 0 {
		return Persona{}, fmt.Errorf("%w: expected 不能为负", ErrInvalid)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, ref := range value.Skills {
		revisions, ok := c.skills[ref.ID]
		if !ok || len(revisions) == 0 {
			return Persona{}, fmt.Errorf("%w: 人格 %q 引用了不存在的技能 %q", ErrInvalid, value.ID, ref.ID)
		}
		if ref.Revision > int64(len(revisions)) {
			return Persona{}, fmt.Errorf("%w: 人格 %q 引用了技能 %q 的版本 %d，最新是 %d",
				ErrInvalid, value.ID, ref.ID, ref.Revision, len(revisions))
		}
	}
	revisions := c.personas[value.ID]
	if expected == 0 {
		if len(revisions) > 0 {
			return Persona{}, fmt.Errorf("%w: 人格 %q 已存在", ErrConflict, value.ID)
		}
		next := clonePersona(value)
		next.Revision = 1
		c.personas[value.ID] = []Persona{next}
		if err := c.saveLocked(); err != nil {
			delete(c.personas, value.ID)
			return Persona{}, err
		}
		return clonePersona(next), nil
	}
	if int64(len(revisions)) != expected {
		return Persona{}, fmt.Errorf("%w: 人格 %q 最新版本是 %d，不是 %d", ErrConflict, value.ID, len(revisions), expected)
	}
	next := clonePersona(value)
	next.Revision = expected + 1
	c.personas[value.ID] = append(revisions, next)
	if err := c.saveLocked(); err != nil {
		c.personas[value.ID] = revisions
		return Persona{}, err
	}
	return clonePersona(next), nil
}

func (c *Catalog) Resolve(personaID string, revision int64, extra []SkillRef) (Resolved, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	persona, err := c.personaLocked(personaID, revision)
	if err != nil {
		return Resolved{}, err
	}
	refs := make([]SkillRef, 0, len(persona.Skills)+len(extra))
	refs = append(refs, persona.Skills...)
	refs = append(refs, extra...)

	resolved := Resolved{
		PersonaID:       persona.ID,
		PersonaRevision: persona.Revision,
		Prompt:          persona.Prompt,
	}
	seen := make(map[string]bool)
	tools := make(map[string]bool)
	for _, ref := range refs {
		if seen[ref.ID] {
			continue
		}
		seen[ref.ID] = true
		skill, err := c.skillLocked(ref.ID, ref.Revision)
		if err != nil {
			return Resolved{}, err
		}
		resolved.Skills = append(resolved.Skills, ResolvedSkill{
			ID:           skill.ID,
			Revision:     skill.Revision,
			Instructions: skill.Instructions,
			Tools:        append([]string(nil), skill.Tools...),
		})
		resolved.Instructions = append(resolved.Instructions, skill.Instructions)
		for _, tool := range skill.Tools {
			if tools[tool] {
				continue
			}
			tools[tool] = true
			resolved.Tools = append(resolved.Tools, tool)
		}
	}
	resolved.Digest = digestResolved(resolved)
	return resolved, nil
}

func (c *Catalog) saveLocked() error {
	stored := storedCatalog{Version: storageVersion}
	for id, revisions := range c.skills {
		stored.Skills = append(stored.Skills, skillRecord{ID: id, Revisions: cloneSkills(revisions)})
	}
	for id, revisions := range c.personas {
		stored.Personas = append(stored.Personas, personaRecord{ID: id, Revisions: clonePersonas(revisions)})
	}
	sort.Slice(stored.Skills, func(i, j int) bool { return stored.Skills[i].ID < stored.Skills[j].ID })
	sort.Slice(stored.Personas, func(i, j int) bool { return stored.Personas[i].ID < stored.Personas[j].ID })
	raw, err := json.MarshalIndent(stored, "", "  ")
	if err != nil {
		return fmt.Errorf("persona: 序列化目录失败：%w", err)
	}
	return writeAtomic(c.path, raw)
}

func writeAtomic(path string, raw []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".personas-*.tmp")
	if err != nil {
		return fmt.Errorf("persona: 创建临时文件失败：%w", err)
	}
	name := tmp.Name()
	cleanup := func() {
		tmp.Close()
		os.Remove(name)
	}
	if err := tmp.Chmod(0o600); err != nil {
		cleanup()
		return fmt.Errorf("persona: 设置临时文件权限失败：%w", err)
	}
	if _, err := tmp.Write(raw); err != nil {
		cleanup()
		return fmt.Errorf("persona: 写临时文件失败：%w", err)
	}
	if err := tmp.Sync(); err != nil {
		cleanup()
		return fmt.Errorf("persona: 同步临时文件失败：%w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return fmt.Errorf("persona: 关闭临时文件失败：%w", err)
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return fmt.Errorf("persona: 替换目录文件失败：%w", err)
	}
	return nil
}

func validateSkill(skill Skill) error {
	if !validID(skill.ID) {
		return fmt.Errorf("%w: 技能 id %q", ErrInvalid, skill.ID)
	}
	if strings.TrimSpace(skill.Name) == "" {
		return fmt.Errorf("%w: 技能 %q 缺名字", ErrInvalid, skill.ID)
	}
	if strings.TrimSpace(skill.Instructions) == "" {
		return fmt.Errorf("%w: 技能 %q 缺说明", ErrInvalid, skill.ID)
	}
	for _, tool := range skill.Tools {
		if strings.TrimSpace(tool) == "" {
			return fmt.Errorf("%w: 技能 %q 有空的工具名", ErrInvalid, skill.ID)
		}
	}
	return nil
}

func validatePersona(value Persona) error {
	if !validID(value.ID) {
		return fmt.Errorf("%w: 人格 id %q", ErrInvalid, value.ID)
	}
	if strings.TrimSpace(value.Name) == "" {
		return fmt.Errorf("%w: 人格 %q 缺名字", ErrInvalid, value.ID)
	}
	if strings.TrimSpace(value.Prompt) == "" {
		return fmt.Errorf("%w: 人格 %q 缺提示词", ErrInvalid, value.ID)
	}
	for _, ref := range value.Skills {
		if !validID(ref.ID) {
			return fmt.Errorf("%w: 人格 %q 引用了非法技能 id %q", ErrInvalid, value.ID, ref.ID)
		}
		if ref.Revision < 0 {
			return fmt.Errorf("%w: 人格 %q 的技能版本不能为负", ErrInvalid, value.ID)
		}
	}
	return nil
}

func validID(id string) bool {
	return idPattern.MatchString(id)
}

func cloneSkill(skill Skill) Skill {
	skill.Tools = append([]string(nil), skill.Tools...)
	return skill
}

func cloneSkills(values []Skill) []Skill {
	out := make([]Skill, len(values))
	for index, value := range values {
		out[index] = cloneSkill(value)
	}
	return out
}

func clonePersona(value Persona) Persona {
	value.Skills = append([]SkillRef(nil), value.Skills...)
	return value
}

func clonePersonas(values []Persona) []Persona {
	out := make([]Persona, len(values))
	for index, value := range values {
		out[index] = clonePersona(value)
	}
	return out
}

func digestResolved(resolved Resolved) string {
	hasher := sha256.New()
	writeString(hasher, "reassay.persona.v1")
	writeString(hasher, resolved.PersonaID)
	writeInt64(hasher, resolved.PersonaRevision)
	writeString(hasher, resolved.Prompt)
	writeInt64(hasher, int64(len(resolved.Skills)))
	for _, skill := range resolved.Skills {
		writeString(hasher, skill.ID)
		writeInt64(hasher, skill.Revision)
		writeString(hasher, skill.Instructions)
		writeInt64(hasher, int64(len(skill.Tools)))
		for _, tool := range skill.Tools {
			writeString(hasher, tool)
		}
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func writeString(hasher hash.Hash, value string) {
	writeInt64(hasher, int64(len(value)))
	hasher.Write([]byte(value))
}

func writeInt64(hasher hash.Hash, value int64) {
	var raw [8]byte
	binary.BigEndian.PutUint64(raw[:], uint64(value))
	hasher.Write(raw[:])
}
