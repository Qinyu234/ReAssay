package modelserver

import (
	"path/filepath"
	"strings"
	"testing"

	"reassay/llm"
	"reassay/setup"
)

func TestSetupKeySourcePrefersBYOK(t *testing.T) {
	store, err := setup.Open(t.TempDir())
	if err != nil {
		t.Fatalf("开 setup：%v", err)
	}
	if _, err := store.Register(setup.Profile{Workspace: t.TempDir()}); err != nil {
		t.Fatalf("注册：%v", err)
	}
	if _, err := store.SetProvider(setup.Provider{Vendor: "openai", Model: "gpt-test"}, "byok-key"); err != nil {
		t.Fatalf("存密钥：%v", err)
	}
	t.Setenv("OPENAI_API_KEY", "env-key")
	key, err := setupKeySource(store)("openai")
	if err != nil {
		t.Fatalf("取密钥：%v", err)
	}
	if key != "byok-key" {
		t.Fatalf("密钥 = %q，期望 BYOK 里的 byok-key", key)
	}
}

func TestSetupKeySourceFallsBackToVendorEnv(t *testing.T) {
	store, err := setup.Open(t.TempDir())
	if err != nil {
		t.Fatalf("开 setup：%v", err)
	}
	if _, err := store.Register(setup.Profile{Workspace: t.TempDir()}); err != nil {
		t.Fatalf("注册：%v", err)
	}
	t.Setenv("OPENAI_API_KEY", "env-key")
	key, err := setupKeySource(store)("openai")
	if err != nil {
		t.Fatalf("环境变量兜底：%v", err)
	}
	if key != "env-key" {
		t.Fatalf("密钥 = %q，期望环境变量里的 env-key", key)
	}

	t.Setenv("OPENAI_API_KEY", "")
	_, err = setupKeySource(store)("openai")
	if err == nil {
		t.Fatal("BYOK 与环境变量都没有时应该报错")
	}
	if !strings.Contains(err.Error(), "BYOK") || !strings.Contains(err.Error(), "OPENAI_API_KEY") {
		t.Fatalf("错误应同时提到 BYOK 与环境变量：%v", err)
	}

	_, err = setupKeySource(store)("https://gateway.invalid/v1")
	if err == nil {
		t.Fatal("未知厂商且没有 BYOK 时应该报错")
	}
	if !strings.Contains(err.Error(), "BYOK") {
		t.Fatalf("错误应提到 BYOK：%v", err)
	}
}

func TestInjectedClientKeepsItsOwnKey(t *testing.T) {
	store, err := setup.Open(t.TempDir())
	if err != nil {
		t.Fatalf("开 setup：%v", err)
	}
	if _, err := store.Register(setup.Profile{Workspace: t.TempDir()}); err != nil {
		t.Fatalf("注册：%v", err)
	}
	if _, err := store.SetProvider(setup.Provider{Vendor: "openai", Model: "gpt-test"}, "byok-key"); err != nil {
		t.Fatalf("存密钥：%v", err)
	}
	client := &llm.Client{Key: func(string) (string, error) { return "injected-key", nil }}
	server, err := New(Config{
		Root:               t.TempDir(),
		Client:             client,
		SetupDir:           store.Dir(),
		ConfigurationsPath: filepath.Join(store.Dir(), "configurations.json"),
	})
	if err != nil {
		t.Fatalf("起 modelserver：%v", err)
	}
	t.Cleanup(func() { _ = server.Close() })
	key, err := server.client.Key("openai")
	if err != nil {
		t.Fatalf("取注入客户端的密钥：%v", err)
	}
	if key != "injected-key" {
		t.Fatalf("注入的客户端被覆盖了：%q", key)
	}
}
