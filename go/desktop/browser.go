package desktop

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

func FindBrowser() (string, error) {
	for _, name := range []string{"msedge", "chrome", "google-chrome", "chromium", "chromium-browser"} {
		if path, err := exec.LookPath(name); err == nil {
			return path, nil
		}
	}
	for _, candidate := range browserPaths() {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, nil
		}
	}
	return "", errors.New("desktop: no supported browser found")
}

func browserPaths() []string {
	var candidates []string
	add := func(base string, suffix string) {
		if base != "" {
			candidates = append(candidates, filepath.Join(base, suffix))
		}
	}
	edge := filepath.Join("Microsoft", "Edge", "Application", "msedge.exe")
	chrome := filepath.Join("Google", "Chrome", "Application", "chrome.exe")
	add(os.Getenv("ProgramFiles(x86)"), edge)
	add(os.Getenv("ProgramFiles"), edge)
	add(os.Getenv("LOCALAPPDATA"), edge)
	add(os.Getenv("ProgramFiles(x86)"), chrome)
	add(os.Getenv("ProgramFiles"), chrome)
	add(os.Getenv("LOCALAPPDATA"), chrome)
	return candidates
}
