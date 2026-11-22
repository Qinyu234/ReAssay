package setup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStateBeforeRegister(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	state, err := store.State()
	if err != nil {
		t.Fatal(err)
	}
	if state.Registered || state.Profile != nil || state.Provider != nil || state.KeySet {
		t.Fatalf("空目录应该是未注册：%+v", state)
	}
	if state.ConfigPath == "" {
		t.Fatal("ConfigPath 不应为空")
	}
}

func TestRegisterDefaultsAndPersists(t *testing.T) {
	dir := t.TempDir()
	world := filepath.Join(dir, "proj")
	if err := os.Mkdir(world, 0o755); err != nil {
		t.Fatal(err)
	}
	store, err := Open(filepath.Join(dir, "cfg"))
	if err != nil {
		t.Fatal(err)
	}
	state, err := store.Register(Profile{Workspace: world})
	if err != nil {
		t.Fatal(err)
	}
	if !state.Registered || state.Profile == nil {
		t.Fatalf("注册后应有 profile：%+v", state)
	}
	if state.Profile.Owner == "" || state.Profile.Project != "proj" || state.Profile.Workspace != world {
		t.Fatalf("缺省值不对：%+v", state.Profile)
	}
	if state.Profile.CreatedAt == 0 {
		t.Fatal("CreatedAt 没写")
	}

	// 重新打开仍读得到——注册必须落盘，不是进程内状态。
	again, err := Open(filepath.Join(dir, "cfg"))
	if err != nil {
		t.Fatal(err)
	}
	got, err := again.State()
	if err != nil {
		t.Fatal(err)
	}
	if !got.Registered || got.Profile == nil || got.Profile.Name != state.Profile.Name {
		t.Fatalf("重新打开丢了注册：%+v", got)
	}
	raw, err := os.ReadFile(got.ConfigPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "api_key") || strings.Contains(string(raw), "sk-") {
		t.Fatalf("setup.json 里不应有密钥：%s", raw)
	}
}

func TestRegisterRejectsBadInput(t *testing.T) {
	dir := t.TempDir()
	store, _ := Open(dir)
	world := filepath.Join(dir, "proj")
	if err := os.Mkdir(world, 0o755); err != nil {
		t.Fatal(err)
	}
	cases := []Profile{
		{Workspace: ""},
		{Workspace: filepath.Join(dir, "missing")},
		{Workspace: filepath.Join(world, "setup.json")},
		{Workspace: world, Owner: "a/b"},
		{Workspace: world, Project: ".."},
	}
	for _, tc := range cases {
		if _, err := store.Register(tc); err == nil {
			t.Fatalf("应该拒绝：%+v", tc)
		}
	}
}

func TestProviderNeedsProfileThenStoresKeySeparately(t *testing.T) {
	dir := t.TempDir()
	world := filepath.Join(dir, "proj")
	if err := os.Mkdir(world, 0o755); err != nil {
		t.Fatal(err)
	}
	store, _ := Open(filepath.Join(dir, "cfg"))
	if _, err := store.SetProvider(Provider{Vendor: "openai", Model: "gpt-x"}, "sk-secret"); err == nil {
		t.Fatal("没注册时不应允许保存密钥")
	}
	if _, err := store.Register(Profile{Workspace: world}); err != nil {
		t.Fatal(err)
	}
	state, err := store.SetProvider(Provider{Vendor: "openai", Model: "gpt-x"}, "sk-secret-1234")
	if err != nil {
		t.Fatal(err)
	}
	if !state.KeySet || state.Provider == nil || state.Provider.KeyHint != "…1234" {
		t.Fatalf("状态不对：%+v", state)
	}
	if strings.Contains(state.Provider.KeyHint, "secret") {
		t.Fatalf("KeyHint 泄漏了密钥：%q", state.Provider.KeyHint)
	}

	// setup.json 不含密钥；credential.json 才含。
	raw, _ := os.ReadFile(state.ConfigPath)
	if strings.Contains(string(raw), "sk-secret-1234") {
		t.Fatalf("setup.json 含密钥：%s", raw)
	}
	cred, err := os.ReadFile(filepath.Join(filepath.Dir(state.ConfigPath), credentialName))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(cred), "sk-secret-1234") {
		t.Fatalf("credential.json 没写密钥：%s", cred)
	}

	key, err := store.Key("openai")
	if err != nil || key != "sk-secret-1234" {
		t.Fatalf("Key() = %q, %v", key, err)
	}
	if _, err := store.Key("anthropic"); err == nil {
		t.Fatal("不同厂商不应拿到同一个密钥")
	}
}

func TestProviderEmptyKeyKeepsSameVendorOnly(t *testing.T) {
	dir := t.TempDir()
	world := filepath.Join(dir, "proj")
	_ = os.Mkdir(world, 0o755)
	store, _ := Open(filepath.Join(dir, "cfg"))
	_, _ = store.Register(Profile{Workspace: world})
	if _, err := store.SetProvider(Provider{Vendor: "openai", Model: "m"}, "k-1"); err != nil {
		t.Fatal(err)
	}
	state, err := store.SetProvider(Provider{Vendor: "openai", Model: "m2"}, "")
	if err != nil {
		t.Fatalf("同厂商空 key 应沿用：%v", err)
	}
	if state.Provider.Model != "m2" || !state.KeySet {
		t.Fatalf("沿用失败：%+v", state.Provider)
	}
	if _, err := store.SetProvider(Provider{Vendor: "anthropic", Model: "m"}, ""); err == nil {
		t.Fatal("换厂商不能沿用旧密钥")
	}
}

func TestProviderValidation(t *testing.T) {
	dir := t.TempDir()
	world := filepath.Join(dir, "proj")
	_ = os.Mkdir(world, 0o755)
	store, _ := Open(filepath.Join(dir, "cfg"))
	_, _ = store.Register(Profile{Workspace: world})
	cases := []Provider{
		{Vendor: "", Model: "m"},
		{Vendor: "nope", Model: "m"},
		{Vendor: "openai", Model: ""},
	}
	for _, tc := range cases {
		if _, err := store.SetProvider(tc, "k"); err == nil {
			t.Fatalf("应该拒绝：%+v", tc)
		}
	}
	if _, err := store.SetProvider(Provider{Vendor: "https://gateway.example/v1", Model: "local"}, "k"); err != nil {
		t.Fatalf("自建网关应允许：%v", err)
	}
}

func TestCatalogueHasKnownVendors(t *testing.T) {
	list := ProviderCatalogue()
	if len(list) < 4 {
		t.Fatalf("厂商目录太短：%d", len(list))
	}
	found := false
	for _, item := range list {
		if item["vendor"] == "openai" {
			found = true
		}
		if strings.Contains(item["env"], "KEY=") {
			t.Fatalf("env 只应是变量名：%q", item["env"])
		}
	}
	if !found {
		t.Fatal("目录里没有 openai")
	}
}
