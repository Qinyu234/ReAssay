package desktop

import (
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
)

func LaunchBrowser(path string, args []string) error {
	cmd := exec.Command(path, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func openBrowser(cfg Config, appURL string, stderr io.Writer) {
	findBrowser := cfg.FindBrowser
	if findBrowser == nil {
		findBrowser = FindBrowser
	}
	launchBrowser := cfg.LaunchBrowser
	if launchBrowser == nil {
		launchBrowser = LaunchBrowser
	}
	browser, err := findBrowser()
	if err != nil {
		fmt.Fprintln(stderr, "No Edge or Chrome found. Open the URL above in a browser.")
		return
	}
	if err := launchBrowser(browser, BrowserArgs(appURL)); err != nil {
		fmt.Fprintf(stderr, "Could not launch %s: %v. Open the URL above in a browser.\n", filepath.Base(browser), err)
	}
}
