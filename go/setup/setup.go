package setup

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"reassay/llm"
	"reassay/world"
)

const (
	configName     = "setup.json"
	credentialName = "credential.json"
)

type Profile struct {
	Name      string `json:"name"`
	Owner     string `json:"owner"`
	Project   string `json:"project"`
	Workspace string `json:"workspace"`
	CreatedAt int64  `json:"created_at"`
}

type Provider struct {
	Vendor    string `json:"vendor"`
	Model     string `json:"model"`
	KeyHint   string `json:"key_hint,omitempty"`
	UpdatedAt int64  `json:"updated_at"`
}

type State struct {
	Registered bool      `json:"registered"`
	Profile    *Profile  `json:"profile,omitempty"`
	Provider   *Provider `json:"provider,omitempty"`
	KeySet     bool      `json:"key_set"`
	ConfigPath string    `json:"config_path"`
}

type configFile struct {
	Version  int       `json:"version"`
	Profile  *Profile  `json:"profile,omitempty"`
	Provider *Provider `json:"provider,omitempty"`
}

type credentialFile struct {
	Version int    `json:"version"`
	Vendor  string `json:"vendor"`
	Key     string `json:"key"`
}

type Store struct {
	dir  string
	mu   sync.Mutex
	path string
	cred string
}

func Open(dir string) (*Store, error) {
	if dir == "" {
		dir = defaultDir()
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("setup: 解析配置目录：%w", err)
	}
	if err := os.MkdirAll(abs, 0o700); err != nil {
		return nil, fmt.Errorf("setup: 建配置目录 %s：%w", abs, err)
	}
	return &Store{
		dir:  abs,
		path: filepath.Join(abs, configName),
		cred: filepath.Join(abs, credentialName),
	}, nil
}

func (s *Store) Dir() string { return s.dir }

func (s *Store) State() (State, error) {
	cfg, err := s.load()
	if err != nil {
		return State{}, err
	}
	out := State{ConfigPath: s.path}
	if cfg.Profile != nil {
		out.Registered = true
		p := *cfg.Profile
		out.Profile = &p
	}
	if cfg.Provider != nil {
		p := *cfg.Provider
		out.Provider = &p
	}
	_, keyErr := s.loadCredential()
	out.KeySet = keyErr == nil
	return out, nil
}

func (s *Store) Register(p Profile) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if strings.TrimSpace(p.Workspace) == "" {
		return State{}, errors.New("setup: 必须给出世界根")
	}
	workspace, err := filepath.Abs(strings.TrimSpace(p.Workspace))
	if err != nil {
		return State{}, fmt.Errorf("setup: 世界根：%w", err)
	}
	info, err := os.Stat(workspace)
	if err != nil {
		return State{}, fmt.Errorf("setup: 世界根不存在：%w", err)
	}
	if !info.IsDir() {
		return State{}, fmt.Errorf("setup: 世界根不是目录：%s", workspace)
	}

	owner := strings.TrimSpace(p.Owner)
	if owner == "" {
		owner = defaultOwner()
	}
	project := strings.TrimSpace(p.Project)
	if project == "" {
		project = filepath.Base(workspace)
	}
	if !world.ValidSegment(owner) {
		return State{}, fmt.Errorf("setup: owner %q 不合法（只允许字母数字、-、_；不能是 . 或 ..）", owner)
	}
	if !world.ValidSegment(project) {
		return State{}, fmt.Errorf("setup: project %q 不合法（只允许字母数字、-、_；不能是 . 或 ..）", project)
	}
	name := strings.TrimSpace(p.Name)
	if name == "" {
		name = owner
	}
	if len(name) > 80 {
		return State{}, errors.New("setup: 显示名最长 80 个字符")
	}

	cfg, err := s.load()
	if err != nil {
		return State{}, err
	}
	cfg.Version = 1
	cfg.Profile = &Profile{
		Name: name, Owner: owner, Project: project,
		Workspace: workspace, CreatedAt: time.Now().UnixMilli(),
	}
	if err := s.save(cfg); err != nil {
		return State{}, err
	}
	return s.stateLocked(cfg)
}

func (s *Store) SetProvider(p Provider, apiKey string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	vendor, err := normalizeVendor(p.Vendor)
	if err != nil {
		return State{}, err
	}
	model := strings.TrimSpace(p.Model)
	if model == "" {
		return State{}, errors.New("setup: 必须给模型名")
	}
	apiKey = strings.TrimSpace(apiKey)
	if len(apiKey) > 8<<10 {
		return State{}, errors.New("setup: 密钥过长")
	}

	cfg, err := s.load()
	if err != nil {
		return State{}, err
	}
	if cfg.Profile == nil {
		return State{}, errors.New("setup: 先注册本地账户，再配置厂商密钥")
	}

	old, oldErr := s.loadCredential()
	if apiKey == "" {
		if oldErr != nil || old.Vendor != vendor {
			return State{}, errors.New("setup: 没有可沿用的密钥；换厂商必须重新填")
		}
		apiKey = old.Key
	}
	if apiKey == "" {
		return State{}, errors.New("setup: 密钥为空")
	}

	if err := s.saveCredential(credentialFile{Version: 1, Vendor: vendor, Key: apiKey}); err != nil {
		return State{}, err
	}
	cfg.Version = 1
	cfg.Provider = &Provider{
		Vendor: vendor, Model: model, KeyHint: keyHint(apiKey),
		UpdatedAt: time.Now().UnixMilli(),
	}
	if err := s.save(cfg); err != nil {
		return State{}, err
	}
	return s.stateLocked(cfg)
}

func (s *Store) Key(vendor string) (string, error) {
	cfg, err := s.load()
	if err != nil {
		return "", err
	}
	if cfg.Provider == nil {
		return "", errors.New("setup: 没有配置 BYOK")
	}
	cred, err := s.loadCredential()
	if err != nil {
		return "", err
	}
	if !sameVendor(cred.Vendor, vendor) {
		return "", fmt.Errorf("setup: 保存的密钥属于 %s，不是 %s", cred.Vendor, vendor)
	}
	return cred.Key, nil
}

func ProviderCatalogue() []map[string]string {
	names := make([]string, 0, len(llm.Vendors))
	for name := range llm.Vendors {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]map[string]string, 0, len(names)+1)
	for _, name := range names {
		v := llm.Vendors[name]
		out = append(out, map[string]string{
			"vendor": name,
			"wire":   string(v.Wire),
			"base":   v.BaseURL,
			"env":    v.Env,
		})
	}
	out = append(out, map[string]string{
		"vendor": "custom",
		"wire":   string(llm.OpenAIChat),
		"base":   "http(s)://…（直接填地址，按 OpenAI 形状发）",
		"env":    "LLM_API_KEY",
	})
	return out
}

func (s *Store) stateLocked(cfg configFile) (State, error) {
	out := State{ConfigPath: s.path}
	if cfg.Profile != nil {
		out.Registered = true
		p := *cfg.Profile
		out.Profile = &p
	}
	if cfg.Provider != nil {
		p := *cfg.Provider
		out.Provider = &p
	}
	_, err := s.loadCredential()
	out.KeySet = err == nil
	return out, nil
}

func (s *Store) load() (configFile, error) {
	var cfg configFile
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, fmt.Errorf("setup: 读 %s：%w", s.path, err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, fmt.Errorf("setup: 解析 %s：%w", s.path, err)
	}
	return cfg, nil
}

func (s *Store) save(cfg configFile) error {
	return writeJSON(s.path, cfg)
}

func (s *Store) loadCredential() (credentialFile, error) {
	var cred credentialFile
	raw, err := os.ReadFile(s.cred)
	if err != nil {
		return cred, err
	}
	if err := json.Unmarshal(raw, &cred); err != nil {
		return cred, fmt.Errorf("setup: 解析 %s：%w", s.cred, err)
	}
	if cred.Key == "" {
		return cred, errors.New("setup: 密钥文件为空")
	}
	return cred, nil
}

func (s *Store) saveCredential(cred credentialFile) error {
	return writeJSON(s.cred, cred)
}

var writeJSON = func(path string, value any) error {
	raw, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return fmt.Errorf("setup: 编码：%w", err)
	}
	raw = append(raw, '\n')
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		return err
	}
	tmp := path + ".tmp-" + hex.EncodeToString(suffix)
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return fmt.Errorf("setup: 写临时文件：%w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("setup: 落盘 %s：%w", path, err)
	}
	return nil
}

func normalizeVendor(raw string) (string, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return "", errors.New("setup: 必须给厂商")
	}
	if strings.HasPrefix(v, "http://") || strings.HasPrefix(v, "https://") {
		if !strings.Contains(v, "://") || strings.HasSuffix(v, "://") {
			return "", fmt.Errorf("setup: 网关地址不完整：%q", v)
		}
		return v, nil
	}
	lower := strings.ToLower(v)
	if _, ok := llm.Vendors[lower]; !ok {
		return "", fmt.Errorf("setup: 未知厂商 %q（也可以直接填 http(s) 网关地址）", raw)
	}
	return lower, nil
}

func sameVendor(a, b string) bool {
	if a == b {
		return true
	}
	return strings.EqualFold(a, b)
}

func keyHint(key string) string {
	runes := []rune(key)
	if len(runes) <= 4 {
		return "已保存"
	}
	return "…" + string(runes[len(runes)-4:])
}

func defaultDir() string {
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".reassay")
	}
	return filepath.Join(".reassay")
}

func defaultOwner() string {
	if current, err := user.Current(); err == nil {
		name := current.Username
		if index := strings.LastIndexAny(name, `\/`); index >= 0 {
			name = name[index+1:]
		}
		if world.ValidSegment(name) {
			return name
		}
	}
	return "me"
}
