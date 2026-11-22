// Package shell 用系统浏览器把回环 URL 打开成「应用窗口」。
//
// 这是分发的壳：不编 GUI，不随包带运行时。Windows 用 Edge / Chrome 的
// --app=，macOS / Linux 同样走 Chromium 系的 --app=；找不到就退回系统默认
// 浏览器（普通标签页），再不行把 URL 交回给调用方打印。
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

// launch 是唯一的进程启动接缝。测试把它换成记录 argv 的假函数，断言
// 「会启动什么」而绝不真的开浏览器。
//
// 它只 Start 不 Wait：浏览器是用户的进程，reassay 退出后它该继续活着；
// 后台 Wait 只是回收子进程，避免 Unix 上留下僵尸。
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

// 这两个接缝让测试能假设「机器上没有任何浏览器」，与 launch 分开：
// 发现候选和真正启动是两件事，测试各自替换。
var (
	browserCandidates = platformBrowsers
	fallbackOpener    = platformOpener
)

type candidate struct {
	name  string // 可执行文件路径或命令名
	label string // 打印给人看的名字
}

// Open 用系统浏览器以「应用窗口」方式打开 url：Edge/Chrome 的 --app= 没有地址栏和
// 标签页，看起来就是一个应用的窗口。找不到就退回默认浏览器（普通标签页），
// 再不行就把 URL 交回给调用方打印。
//
// 返回的 how 描述实际用了哪条路；遇到错误时也尽量填好，方便调用方连着 URL
// 一起打印。Open 不阻塞等待浏览器退出。
func Open(ctx context.Context, url string) (how string, err error) {
	if strings.TrimSpace(url) == "" {
		return "", errors.New("shell: URL 为空")
	}

	// 显式覆盖优先，哪怕路径不存在也照用：用户既然点名了，就由用户承担。
	if name := strings.TrimSpace(os.Getenv("REASSAY_BROWSER")); name != "" {
		name = resolveCommand(name)
		how = "REASSAY_BROWSER=" + name
		if err := launch(ctx, name, appArgs(url)); err != nil {
			return how, fmt.Errorf("shell: 用 %s 打开失败：%w", name, err)
		}
		return how, nil
	}

	var tried []string
	for _, browser := range browserCandidates() {
		if err := launch(ctx, browser.name, appArgs(url)); err != nil {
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

// appArgs 是 Chromium 系「应用窗口」的启动参数。
//
// --user-data-dir 不是可选项：浏览器已经在用默认 profile 时，新起的进程会把
// 命令行交给已有进程，--app / --window-size 可能被忽略，最后得到一个普通标签页。
// 独立 profile 保证每次都是新进程、真应用窗口，也把 cookie / 缓存关在
// <state>/browser-profile 里，不污染用户日常浏览器。
func appArgs(url string) []string {
	return []string{
		"--app=" + url,
		"--window-size=1280,860",
		"--user-data-dir=" + profileDir(),
		"--no-first-run",
	}
}

// profileDir 是独立浏览器 profile 的目录，与 store.Home 同一套规则：
// $REASSAY_HOME，否则 ~/.reassay，家目录不可用时退到 <cwd>/.reassay。
func profileDir() string {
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
	// 建目录是尽力而为；浏览器自己也会建，失败时让它的报错说话。
	_ = os.MkdirAll(dir, 0o755)
	return dir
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

// platformBrowsers 按「Windows 上大概率装了谁」排序：Edge 是系统自带，
// Chrome 是常见补充；macOS / Linux 同理。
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
			break // 同一族只取第一个找到的
		}
	}
	return out
}

// platformOpener 是「没有 Chromium 系浏览器」时的最后一条路：用系统默认
// 浏览器打开普通标签页。ok=false 表示连这个都没有，只能打印 URL。
func platformOpener(url string) (name, label string, args []string, ok bool) {
	switch runtime.GOOS {
	case "windows":
		if path, err := exec.LookPath("cmd"); err == nil {
			// start 的第一个带引号参数会被当成窗口标题，所以先给一个空标题。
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
