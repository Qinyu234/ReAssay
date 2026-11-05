// Reassay desktop shell — Wails v3 (Go), replacing the Electron/Node shell.
//
// Shape: start the Go server as a child process, then point Wails' assetserver
// at it through a reverse proxy. The window loads "/" on Wails' own protocol;
// every relative htmx request (/ui/backtests, /static/*, /v1/*) is proxied to
// the server. No external URL is opened, no Node/Electron runtime is needed.
//
// This is a separate Go module on purpose: the deliverable server in go/
// stays pure-standard-library and builds with GOPROXY=off. Wails only lives
// in this optional desktop target.

package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func main() {
	serverExe, err := findServer()
	if err != nil {
		log.Fatal(err)
	}

	addr := os.Getenv("REASSAY_ADDR")
	if addr == "" {
		addr = "127.0.0.1:" + freePort()
	}
	cmd := exec.Command(serverExe, "-addr", addr, "-state", stateDir())
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		log.Fatalf("start %s: %v", serverExe, err)
	}

	base := "http://" + addr
	if err := waitForHealth(base + "/v1/health"); err != nil {
		_ = cmd.Process.Kill()
		log.Fatal(err)
	}

	target, err := url.Parse(base)
	if err != nil {
		_ = cmd.Process.Kill()
		log.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)

	app := application.New(application.Options{
		Name:        "Reassay",
		Description: "Paired intervention over an addressable agent history",
		Assets: application.AssetOptions{
			Handler:        proxy,
			DisableLogging: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:       "Reassay",
		URL:         "/",
		Width:       1440,
		Height:      900,
		MinWidth:    960,
		MinHeight:   620,
		DevToolsEnabled: false,
	})

	runErr := app.Run()
	_ = cmd.Process.Kill()
	_ = cmd.Wait()
	if runErr != nil {
		log.Fatal(runErr)
	}
}

// findServer prefers an explicit override, then a server exe shipped beside
// the desktop exe, then the repo-local development build.
func findServer() (string, error) {
	if p := os.Getenv("REASSAY_SERVER"); p != "" {
		return p, nil
	}
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "reassay.exe"),
			filepath.Join(dir, "..", "..", "go", "reassay.exe"))
	}
	candidates = append(candidates, filepath.Join("..", "..", "go", "reassay.exe"))
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			abs, err := filepath.Abs(candidate)
			if err == nil {
				return abs, nil
			}
			return candidate, nil
		}
	}
	return "", fmt.Errorf("reassay server not found; set REASSAY_SERVER or run bash go/build.sh first (looked in: %v)", candidates)
}

func stateDir() string {
	if p := os.Getenv("REASSAY_STATE"); p != "" {
		return p
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Join(filepath.Dir(exe), ".reassay-state")
	}
	return ".reassay-state"
}

// freePort avoids colliding with an already-running server. There is a small
// TOCTOU window, but a failure is visible immediately through waitForHealth.
func freePort() string {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "18123"
	}
	defer listener.Close()
	return strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
}

func waitForHealth(healthURL string) error {
	client := &http.Client{Timeout: time.Second}
	deadline := time.Now().Add(40 * time.Second)
	for time.Now().Before(deadline) {
		resp, err := client.Get(healthURL)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("the Go server did not become ready at %s", healthURL)
}
