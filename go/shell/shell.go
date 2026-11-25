package shell

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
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
		return "", errors.New("shell: URL is empty")
	}
	if name := strings.TrimSpace(os.Getenv("REASSAY_BROWSER")); name != "" {
		name = resolveCommand(name)
		how = "REASSAY_BROWSER=" + name
		args, err := appArgs(url)
		if err != nil {
			return how, err
		}
		if err := launch(ctx, name, args); err != nil {
			return how, fmt.Errorf("shell: failed to open with %s: %w", name, err)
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
			tried = append(tried, browser.label+": "+err.Error())
			continue
		}
		return browser.label + " --app", nil
	}
	if name, label, args, ok := fallbackOpener(url); ok {
		how = label + " (default browser, normal tab)"
		if err := launch(ctx, name, args); err != nil {
			return how, fmt.Errorf("shell: failed to open with %s: %w", name, err)
		}
		return how, nil
	}
	how = "open manually (no browser found)"
	msg := "shell: no Edge / Chrome / default browser opener found; open this URL manually: " + url
	if len(tried) > 0 {
		msg += "; tried: " + strings.Join(tried, "; ")
	}
	return how, errors.New(msg)
}
