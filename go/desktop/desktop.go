package desktop

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
)

type Config struct {
	StaticDir     string
	Addr          string
	NoBrowser     bool
	Handler       http.Handler
	Stdout        io.Writer
	Stderr        io.Writer
	FindBrowser   func() (string, error)
	LaunchBrowser func(string, []string) error
}

func Handler(staticDir string) http.Handler {
	return http.FileServer(http.Dir(staticDir))
}

func AppURL(address string) (string, error) {
	host, portText, err := net.SplitHostPort(address)
	if err != nil {
		return "", fmt.Errorf("desktop: invalid address: %w", err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil || port < 1 || port > 65535 {
		return "", errors.New("desktop: invalid port")
	}
	if host == "localhost" {
		host = "127.0.0.1"
	}
	ip := net.ParseIP(host)
	if ip == nil || !ip.IsLoopback() {
		return "", errors.New("desktop: address must use loopback")
	}
	return (&url.URL{Scheme: "http", Host: net.JoinHostPort(host, strconv.Itoa(port)), Path: "/"}).String(), nil
}

func BrowserArgs(appURL string) []string {
	return []string{"--app=" + appURL}
}
