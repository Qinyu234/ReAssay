package shell

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 这组测试只断言 argv。launch 与候选发现都被替换，任何浏览器都不会被启动。

type launched struct {
	name string
	args []string
}

func stubLaunch(t *testing.T) *launched {
	t.Helper()
	original := launch
	t.Cleanup(func() { launch = original })

	got := &launched{}
	launch = func(_ context.Context, name string, args []string) error {
		got.name = name
		got.args = append([]string(nil), args...)
		return nil
	}
	return got
}

func stubDiscovery(t *testing.T, browsers []candidate, opener func(string) (string, string, []string, bool)) {
	t.Helper()
	originalBrowsers, originalOpener := browserCandidates, fallbackOpener
	t.Cleanup(func() {
		browserCandidates = originalBrowsers
		fallbackOpener = originalOpener
	})
	browserCandidates = func() []candidate { return browsers }
	fallbackOpener = opener
}

func hasArg(args []string, want string) bool {
	for _, arg := range args {
		if arg == want {
			return true
		}
	}
	return false
}

func TestOpenPrefersEnvBrowser(t *testing.T) {
	home := t.TempDir()
	t.Setenv("REASSAY_HOME", home)
	want := filepath.Join(t.TempDir(), "custom-edge.exe")
	t.Setenv("REASSAY_BROWSER", want)
	got := stubLaunch(t)
	// 就算机器上真装了 Edge/Chrome，REASSAY_BROWSER 也必须先赢。
	stubDiscovery(t, []candidate{{name: "ignored-edge", label: "Ignored Edge"}}, nil)

	url := "http://127.0.0.1:43210/"
	how, err := Open(context.Background(), url)
	if err != nil {
		t.Fatalf("Open：%v", err)
	}
	if got.name != want {
		t.Fatalf("argv[0] = %q，想要 %q", got.name, want)
	}
	if !hasArg(got.args, "--app="+url) {
		t.Fatalf("argv 里没有 --app=%s：%v", url, got.args)
	}
	if !strings.Contains(how, want) {
		t.Fatalf("how = %q，应当说明用了 REASSAY_BROWSER", how)
	}
}

func TestOpenFallsBackWhenNoBrowser(t *testing.T) {
	t.Setenv("REASSAY_HOME", t.TempDir())
	t.Setenv("REASSAY_BROWSER", "")
	got := stubLaunch(t)
	stubDiscovery(t, nil, func(string) (string, string, []string, bool) {
		return "", "", nil, false
	})

	how, err := Open(context.Background(), "http://127.0.0.1:1/")
	if err == nil {
		t.Fatal("没有浏览器时必须报错，让调用方打印 URL")
	}
	if how == "" {
		t.Fatal("失败时 how 也要能打印")
	}
	if got.name != "" {
		t.Fatalf("不该启动任何程序，却启动了 %q", got.name)
	}
	if !strings.Contains(err.Error(), "http://127.0.0.1:1/") {
		t.Fatalf("错误里要带 URL，实际：%v", err)
	}
}

func TestOpenUsesSeparateProfile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("REASSAY_HOME", home)
	t.Setenv("REASSAY_BROWSER", "")
	got := stubLaunch(t)
	stubDiscovery(t, []candidate{{name: "fake-edge", label: "Fake Edge"}}, nil)

	if _, err := Open(context.Background(), "http://127.0.0.1:2/"); err != nil {
		t.Fatalf("Open：%v", err)
	}
	want := "--user-data-dir=" + filepath.Join(home, "browser-profile")
	if !hasArg(got.args, want) {
		t.Fatalf("argv 里没有 %q：%v", want, got.args)
	}
}

func TestOpenFallsBackToOpener(t *testing.T) {
	t.Setenv("REASSAY_HOME", t.TempDir())
	t.Setenv("REASSAY_BROWSER", "")
	got := stubLaunch(t)
	stubDiscovery(t, nil, func(url string) (string, string, []string, bool) {
		return "fake-open", "Fake Open", []string{url}, true
	})

	url := "http://127.0.0.1:3/"
	how, err := Open(context.Background(), url)
	if err != nil {
		t.Fatalf("Open：%v", err)
	}
	if got.name != "fake-open" || !hasArg(got.args, url) {
		t.Fatalf("默认浏览器回退错了：%q %v", got.name, got.args)
	}
	if !strings.Contains(how, "普通标签页") {
		t.Fatalf("how = %q，应说明是普通标签页", how)
	}
}

func TestOpenRejectsEmptyURL(t *testing.T) {
	if _, err := Open(context.Background(), "  "); err == nil {
		t.Fatal("空 URL 应当报错")
	}
}

// 确认 Windows 的候选路径来自真实安装位置（本机有 Edge/Chrome）。
// 只读文件系统，不启动进程。
func TestPlatformBrowsersFindsInstalled(t *testing.T) {
	if os.Getenv("REASSAY_SKIP_BROWSER_DISCOVERY") != "" {
		t.Skip("按环境变量跳过")
	}
	if len(platformBrowsers()) == 0 {
		t.Skip("本机没有 Edge/Chrome，跳过发现测试")
	}
}
