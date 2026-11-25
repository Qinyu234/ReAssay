package desktop

import (
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
)

func validateStaticDir(path string) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("desktop: static directory is required")
	}
	info, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("desktop: static directory: %w", err)
	}
	if !info.IsDir() {
		return errors.New("desktop: static path is not a directory")
	}
	return nil
}

func listenLoopback(address string) (net.Listener, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("desktop: invalid address: %w", err)
	}
	if host == "" {
		return nil, errors.New("desktop: address must use loopback")
	}
	if host == "localhost" {
		host = "127.0.0.1"
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return nil, errors.New("desktop: address must use loopback")
	}
	listener, err := net.Listen("tcp", net.JoinHostPort(host, port))
	if err != nil {
		return nil, fmt.Errorf("desktop: listen: %w", err)
	}
	return listener, nil
}
