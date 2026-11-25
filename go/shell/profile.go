package shell

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func appArgs(url string) ([]string, error) {
	dir, err := profileDir()
	if err != nil {
		return nil, err
	}
	return []string{
		"--app=" + url, "--window-size=1280,860", "--user-data-dir=" + dir, "--no-first-run",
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
		return "", fmt.Errorf("shell: create browser profile directory %s: %w", dir, err)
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
