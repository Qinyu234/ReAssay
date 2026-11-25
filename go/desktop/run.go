package desktop

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"
)

func Run(ctx context.Context, cfg Config) error {
	if err := validateStaticDir(cfg.StaticDir); err != nil {
		return err
	}
	if cfg.Addr == "" {
		cfg.Addr = "127.0.0.1:0"
	}
	listener, err := listenLoopback(cfg.Addr)
	if err != nil {
		return err
	}
	defer listener.Close()
	appURL, err := AppURL(listener.Addr().String())
	if err != nil {
		return err
	}
	stdout := cfg.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stderr := cfg.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}
	handler := cfg.Handler
	if handler == nil {
		handler = Handler(cfg.StaticDir)
	}
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	fmt.Fprintf(stdout, "ReAssay desktop\n%s\n", appURL)
	if !cfg.NoBrowser {
		openBrowser(cfg, appURL, stderr)
	}
	return serve(ctx, server, listener)
}
