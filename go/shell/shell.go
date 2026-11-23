package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var launch = func(ctx context.Context, name string, args []string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

var (
	browserCandidates = platformBrowsers
	fallbackOpener    = platformOpener
)

type candidate struct {
	name  string
	label string
}

func Open(ctx context.Context, url string) (how string, err error) {
	if strings.TrimSpace(url) == "" {
		return "", errors.New("shell: URL 为空")
	}

	if name := strings.TrimSpace(os.Getenv("REASSAY_BROWSER")); name != "" {
		name = resolveCommand(name)
		how = "REASSAY_BROWSER=" + name
		args, err := appArgs(url)
		if err != nil {
			return how, err
		}
		if err := launch(ctx, name, args); err != nil {
			return how, fmt.Errorf("shell: 用 %s 打开失败：%w", name, err)
		}
		return how, nil
	}

	var tried []string
	for _, browser := range browserCandidates() {
		args, err := appArgs(url)
		if err != nil {
			return "", err
		}
		if err := launch(ctx, browser.name, args); err != nil {
			tried = append(tried, browser.label+"："+err.Error())
			continue
		}
		return browser.label + " --app", nil
	}

	if name, label, args, ok := fallbackOpener(url); ok {
		how = label + "（默认浏览器，普通标签页）"
		if err := launch(ctx, name, args); err != nil {
			return how, fmt.Errorf("shell: 用 %s 打开失败：%w", name, err)
		}
		return how, nil
	}

	how = "手动打开（没找到浏览器）"
	msg := "shell: 没找到 Edge / Chrome / 默认浏览器打开方式，请手动打开 " + url
	if len(tried) > 0 {
		msg += "；试过：" + strings.Join(tried, "；")
	}
	return how, errors.New(msg)
}

func appArgs(url string) ([]string, error) {
	dir, err := profileDir()
	if err != nil {
		return nil, err
	}
	return []string{
		"--app=" + url,
		"--window-size=1280,860",
		"--user-data-dir=" + dir,
		"--no-first-run",
	}, nil
}

func profileDir() (string, error) {
	base := os.Getenv("REASSAY_HOME")
	if base == "" {
		if home, err := os.UserHomeDir(); err == nil {
			base = filepath.Join(home, ".reassay")
		} else {
			wd, err := os.Getwd()
			if err != nil {
				wd = "."
			}
			base = filepath.Join(wd, ".reassay")
		}
	}
	dir := filepath.Join(base, "browser-profile")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("shell: 创建浏览器配置目录 %s：%w", dir, err)
	}
	return dir, nil
}

func resolveCommand(name string) string {
	if filepath.IsAbs(name) || strings.ContainsAny(name, `/\`) {
		return name
	}
	if path, err := exec.LookPath(name); err == nil {
		return path
	}
	return name
}

func platformBrowsers() []candidate {
	switch runtime.GOOS {
	case "windows":
		var out []candidate
		seen := map[string]bool{}
		add := func(path, label string) {
			if path == "" || seen[path] || !isFile(path) {
				return
			}
			seen[path] = true
			out = append(out, candidate{name: path, label: label})
		}
		edgeDirs := []string{
			os.Getenv("ProgramFiles(x86)"),
			os.Getenv("ProgramFiles"),
			os.Getenv("LOCALAPPDATA"),
		}
		for _, dir := range edgeDirs {
			if dir == "" {
				continue
			}
			add(filepath.Join(dir, "Microsoft", "Edge", "Application", "msedge.exe"), "Microsoft Edge")
		}
		chromeDirs := []string{
			os.Getenv("ProgramFiles"),
			os.Getenv("ProgramFiles(x86)"),
			os.Getenv("LOCALAPPDATA"),
		}
		for _, dir := range chromeDirs {
			if dir == "" {
				continue
			}
			add(filepath.Join(dir, "Google", "Chrome", "Application", "chrome.exe"), "Google Chrome")
		}
		return out

	case "darwin":
		home, _ := os.UserHomeDir()
		var out []candidate
		seen := map[string]bool{}
		add := func(path, label string) {
			if path == "" || seen[path] || !isFile(path) {
				return
			}
			seen[path] = true
			out = append(out, candidate{name: path, label: label})
		}
		for _, root := range []string{"/Applications", filepath.Join(home, "Applications")} {
			if root == "" {
				continue
			}
			add(filepath.Join(root, "Microsoft Edge.app", "Contents", "MacOS", "Microsoft Edge"), "Microsoft Edge")
			add(filepath.Join(root, "Google Chrome.app", "Contents", "MacOS", "Google Chrome"), "Google Chrome")
			add(filepath.Join(root, "Chromium.app", "Contents", "MacOS", "Chromium"), "Chromium")
		}
		return out

	default:
		return lookPathBrowsers(
			[]string{"microsoft-edge", "microsoft-edge-stable"},
			[]string{"google-chrome", "google-chrome-stable"},
			[]string{"chromium", "chromium-browser"},
		)
	}
}

func lookPathBrowsers(groups ...[]string) []candidate {
	var out []candidate
	for _, group := range groups {
		for _, name := range group {
			path, err := exec.LookPath(name)
			if err != nil {
				continue
			}
			label := name
			switch {
			case strings.Contains(name, "edge"):
				label = "Microsoft Edge"
			case strings.Contains(name, "chrome"):
				label = "Google Chrome"
			case strings.Contains(name, "chromium"):
				label = "Chromium"
			}
			out = append(out, candidate{name: path, label: label})
			break
		}
	}
	return out
}

func platformOpener(url string) (name, label string, args []string, ok bool) {
	switch runtime.GOOS {
	case "windows":
		if path, err := exec.LookPath("cmd"); err == nil {
			return path, "cmd start", []string{"/c", "start", "", url}, true
		}
	case "darwin":
		if path, err := exec.LookPath("open"); err == nil {
			return path, "open", []string{url}, true
		}
	default:
		if path, err := exec.LookPath("xdg-open"); err == nil {
			return path, "xdg-open", []string{url}, true
		}
	}
	return "", "", nil, false
}

func isFile(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
