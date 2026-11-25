package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"reassay/modelserver"
	"reassay/store"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8790", "listen address (loopback only)")
	root := flag.String("root", "", "state directory; defaults to ~/.reassay/modelserver (honors REASSAY_HOME)")
	db := flag.String("db", "", "session SQLite database; defaults to sessions.db under the state directory")
	seats := flag.Int("seats", 4, "max in-flight calls per provider")
	configurations := flag.String("configurations", filepath.Join(store.Home(), "configurations.json"), "configuration store file; defaults to configurations.json under $REASSAY_HOME or ~/.reassay")
	flag.Parse()

	host, _, err := net.SplitHostPort(*addr)
	if err != nil {
		fail("cannot parse address: " + err.Error())
	}
	if host != "" && host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			fail(fmt.Sprintf("%s is not a loopback address: this service only listens on the local machine", host))
		}
	}

	server, err := modelserver.New(modelserver.Config{
		Root:               *root,
		SessionDB:          *db,
		Seats:              *seats,
		ConfigurationsPath: *configurations,
	})
	if err != nil {
		fail(err.Error())
	}
	defer server.Close()
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		fail("listen failed: " + err.Error())
	}

	httpServer := &http.Server{Handler: server.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := httpServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fail("server stopped: " + err.Error())
		}
	}()

	fmt.Printf("modelserver listening on http://%s\n", listener.Addr())
	fmt.Printf("token file %s\n", filepath.Join(server.Root(), "token"))
	fmt.Printf("seats %d / provider; state directory %s\n", *seats, server.Root())

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, "modelserver: "+strings.TrimSpace(message))
	os.Exit(1)
}
