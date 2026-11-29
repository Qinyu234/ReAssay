package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"reassay/internal/user/api"
)

const (
	listenAddress = "127.0.0.1:8787"
	writeTimeout  = 150 * time.Second
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "reassay:", err)
		os.Exit(1)
	}
}

func run() error {
	root, err := resolveRoot()
	if err != nil {
		return err
	}
	token, err := loadToken(root)
	if err != nil {
		return err
	}
	server, err := api.New(api.Options{
		Root:    root,
		Token:   token,
		Version: version(),
	})
	if err != nil {
		return err
	}
	defer func() { _ = server.Close() }()

	httpServer := &http.Server{
		Addr:              listenAddress,
		Handler:           server.Handler(),
		WriteTimeout:      writeTimeout,
		ReadHeaderTimeout: 10 * time.Second,
	}
	errorsCh := make(chan error, 1)
	go func() {
		err := httpServer.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errorsCh <- err
			return
		}
		errorsCh <- nil
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	select {
	case err := <-errorsCh:
		return err
	case <-signals:
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(ctx); err != nil {
			_ = httpServer.Close()
			return err
		}
		return <-errorsCh
	}
}

func resolveRoot() (string, error) {
	if raw := strings.TrimSpace(os.Getenv("REASSAY_ROOT")); raw != "" {
		absolute, err := filepath.Abs(raw)
		if err != nil {
			return "", errors.New("resolve data directory failed")
		}
		return absolute, nil
	}
	current, err := os.Getwd()
	if err != nil {
		return "", errors.New("resolve working directory failed")
	}
	return current, nil
}

func loadToken(root string) (string, error) {
	dataDir := filepath.Join(root, ".reassay")
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return "", errors.New("create data directory failed")
	}
	path := filepath.Join(dataDir, "token")
	data, err := os.ReadFile(path)
	if err == nil {
		token := strings.TrimSpace(string(data))
		if token != "" {
			return token, nil
		}
		err = errors.New("empty token file")
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) && !strings.Contains(err.Error(), "empty token") {
		return "", errors.New("read local token failed")
	}
	token, err := generateToken()
	if err != nil {
		return "", err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return "", errors.New("create local token failed")
	}
	_, writeErr := file.WriteString(token + "\n")
	syncErr := file.Sync()
	chmodErr := file.Chmod(0o600)
	closeErr := file.Close()
	if writeErr != nil || syncErr != nil || chmodErr != nil || closeErr != nil {
		return "", errors.New("write local token failed")
	}
	return token, nil
}

func generateToken() (string, error) {
	var random [32]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", errors.New("generate local token failed")
	}
	return hex.EncodeToString(random[:]), nil
}

func version() string {
	if raw := strings.TrimSpace(os.Getenv("REASSAY_VERSION")); raw != "" {
		return raw
	}
	return "dev"
}
