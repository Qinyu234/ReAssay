package shell

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func platformBrowsers() []candidate {
	switch runtime.GOOS {
	case "windows":
		return windowsBrowsers()
	case "darwin":
		return darwinBrowsers()
	default:
		return lookPathBrowsers(
			[]string{"microsoft-edge", "microsoft-edge-stable"},
			[]string{"google-chrome", "google-chrome-stable"},
			[]string{"chromium", "chromium-browser"},
		)
	}
}

func windowsBrowsers() []candidate {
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
		os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles"), os.Getenv("LOCALAPPDATA"),
	}
	for _, dir := range edgeDirs {
		if dir != "" {
			add(filepath.Join(dir, "Microsoft", "Edge", "Application", "msedge.exe"), "Microsoft Edge")
		}
	}
	chromeDirs := []string{
		os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("LOCALAPPDATA"),
	}
	for _, dir := range chromeDirs {
		if dir != "" {
			add(filepath.Join(dir, "Google", "Chrome", "Application", "chrome.exe"), "Google Chrome")
		}
	}
	return out
}

func darwinBrowsers() []candidate {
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
