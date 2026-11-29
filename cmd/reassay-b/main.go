package main

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"reassay/internal/alt/kernel/journal"
	"reassay/internal/alt/user/api"
)

func main() {
	root := flag.String("root", ".", "local data root")
	address := flag.String("addr", "127.0.0.1:8788", "loopback listen address")
	tokenPath := flag.String("token-file", "", "local token file")
	version := flag.String("version", "reassay-b-dev", "server version")
	turnDeadline := flag.Duration("turn-run-deadline", 120*time.Second, "provider turn deadline")
	flag.Parse()
	if err := run(*root, *address, *tokenPath, *version, *turnDeadline); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run(root, address, tokenPath, version string, turnDeadline time.Duration) error {
	if strings.TrimSpace(root) == "" {
		return errors.New("root is required")
	}
	if turnDeadline < 10*time.Second || turnDeadline > 600*time.Second {
		return errors.New("turn-run-deadline must be between 10s and 600s")
	}
	if !loopbackAddress(address) {
		return errors.New("listen address must be loopback")
	}
	absoluteRoot, err := filepath.Abs(root)
	if err != nil {
		return errors.New("invalid data root")
	}
	if tokenPath == "" {
		dataDirectory := absoluteRoot
		if filepath.Base(dataDirectory) != ".reassay" {
			dataDirectory = filepath.Join(dataDirectory, ".reassay")
		}
		tokenPath = filepath.Join(dataDirectory, "token")
	}
	token, err := loadToken(tokenPath)
	if err != nil {
		return err
	}
	serverOptions := api.Options{Root: absoluteRoot, Token: token, Version: version, TurnRunDeadline: turnDeadline}
	application, err := api.New(serverOptions)
	if err != nil {
		return errors.New("server initialization failed")
	}
	defer application.Close()
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return errors.New("loopback listener could not be started")
	}
	writeTimeout := 150 * time.Second
	if minimum := turnDeadline + 30*time.Second; writeTimeout < minimum {
		writeTimeout = minimum
	}
	server := &http.Server{Handler: application.Handler(), ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: writeTimeout, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	signals, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errorsChannel := make(chan error, 1)
	go func() {
		errorsChannel <- server.Serve(listener)
	}()
	log.Printf("ReAssay B listening on %s", listener.Addr().String())
	select {
	case err := <-errorsChannel:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return errors.New("local server failed")
		}
		return nil
	case <-signals.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), turnDeadline+30*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			_ = server.Close()
			return errors.New("graceful shutdown failed")
		}
		return nil
	}
}

func loadToken(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errors.New("token path is required")
	}
	data, err := os.ReadFile(path)
	if err == nil {
		info, statErr := os.Lstat(path)
		if statErr != nil || !info.Mode().IsRegular() {
			return "", errors.New("token file is not regular")
		}
		if err := journal.SecurePath(path, false); err != nil {
			return "", errors.New("token permissions could not be enforced")
		}
		token := strings.TrimSpace(string(data))
		if token == "" || len(token) > 4096 {
			return "", errors.New("token file is invalid")
		}
		return token, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("token file could not be read")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", errors.New("token directory could not be created")
	}
	if err := journal.SecurePath(filepath.Dir(path), true); err != nil {
		return "", errors.New("token directory permissions could not be enforced")
	}
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", errors.New("token randomness is unavailable")
	}
	token := base64.RawURLEncoding.EncodeToString(random)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", errors.New("token file could not be created")
	}
	if _, err := file.WriteString(token + "\n"); err != nil {
		_ = file.Close()
		return "", errors.New("token file could not be written")
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return "", errors.New("token file could not be synchronized")
	}
	if err := file.Close(); err != nil {
		return "", errors.New("token file could not be closed")
	}
	if err := journal.SecurePath(path, false); err != nil {
		return "", errors.New("token permissions could not be enforced")
	}
	return token, nil
}

func loopbackAddress(address string) bool {
	host, port, err := net.SplitHostPort(address)
	if err != nil || port == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
