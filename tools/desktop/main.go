package main

import (
	"context"
	"os/exec"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type App struct {
	ctx context.Context
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) runReassay(args ...string) (string, error) {
	out, err := exec.Command("reassay", args...).Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func (a *App) Records(root string) (string, error) { return a.runReassay("records", root) }
func (a *App) Verify(root string) (string, error)  { return a.runReassay("verify", root) }
func (a *App) Read(root, path string) (string, error) {
	return a.runReassay("read", root, path)
}
func (a *App) Write(root, path, content string) (string, error) {
	return a.runReassay("write", root, path, content)
}

func main() {
	app := application.New(application.Options{
		Name:        "Reassay",
		Description: "FS subtree workspace assay shell",
	})

	app.NewWebviewWindowWithOptions(application.WebviewWindowOptions{
		Title:  "Reassay",
		Width:  900,
		Height: 640,
		URL:    "frontend/index.html",
	})

	app.Run()
}
