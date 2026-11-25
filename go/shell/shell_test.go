package shell

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
	stubDiscovery(t, []candidate{{name: "ignored-edge", label: "Ignored Edge"}}, nil)

	url := "http://127.0.0.1:43210/"
	how, err := Open(context.Background(), url)
	if err != nil {
		t.Fatalf("Open：%v", err)
	}
	if got.name != want {
		t.Fatalf("argv[0] = %q, want %q", got.name, want)
	}
	if !hasArg(got.args, "--app="+url) {
		t.Fatalf("argv does not contain --app=%s: %v", url, got.args)
	}
	if !strings.Contains(how, want) {
		t.Fatalf("how = %q, should mention REASSAY_BROWSER", how)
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
		t.Fatal("without a browser it must error so the caller can print the URL")
	}
	if how == "" {
		t.Fatal("how must still be printable on failure")
	}
	if got.name != "" {
		t.Fatalf("no program should be launched, but %q was launched", got.name)
	}
	if !strings.Contains(err.Error(), "http://127.0.0.1:1/") {
		t.Fatalf("the error must include the URL, got: %v", err)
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
		t.Fatalf("argv does not contain %q: %v", want, got.args)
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
		t.Fatalf("default browser fallback is wrong: %q %v", got.name, got.args)
	}
	if !strings.Contains(how, "normal tab") {
		t.Fatalf("how = %q, should indicate a regular tab", how)
	}
}

func TestOpenRejectsEmptyURL(t *testing.T) {
	if _, err := Open(context.Background(), "  "); err == nil {
		t.Fatal("an empty URL should report an error")
	}
}

func TestPlatformBrowsersFindsInstalled(t *testing.T) {
	if os.Getenv("REASSAY_SKIP_BROWSER_DISCOVERY") != "" {
		t.Skip("skipped based on an environment variable")
	}
	if len(platformBrowsers()) == 0 {
		t.Skip("no Edge/Chrome on this machine; skipping the discovery test")
	}
}
