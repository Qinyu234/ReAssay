package main

import (
	"net"
	"strconv"
	"testing"
)

func TestFreePortReturnsAnUsablePort(t *testing.T) {
	port := freePort()
	n, err := strconv.Atoi(port)
	if err != nil || n <= 0 || n > 65535 {
		t.Fatalf("freePort returned an invalid port %q: %v", port, err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:"+port)
	if err != nil {
		t.Fatalf("freePort returned a busy port %s: %v", port, err)
	}
	_ = listener.Close()
}

func TestEnvironmentOverrides(t *testing.T) {
	t.Setenv("REASSAY_SERVER", "C:/tmp/reassay-server.exe")
	got, err := findServer()
	if err != nil || got != "C:/tmp/reassay-server.exe" {
		t.Fatalf("REASSAY_SERVER must win, got %q err=%v", got, err)
	}

	t.Setenv("REASSAY_STATE", "C:/tmp/reassay-state")
	if got := stateDir(); got != "C:/tmp/reassay-state" {
		t.Fatalf("REASSAY_STATE must win, got %q", got)
	}
}
