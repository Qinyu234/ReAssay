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

	"reassay/executor"
	"reassay/mcpserver"
	"reassay/modelserver"
	"reassay/store"
	"reassay/world"
)

func main() {
	root := flag.String("root", ".", "world root (this project)")
	addr := flag.String("addr", "127.0.0.1:8791", "listen address (loopback only)")
	db := flag.String("db", "", "session database address; empty means the default SQLite")
	modelURL := flag.String("model", "", "modelserver address (e.g. http://127.0.0.1:8790); empty means no model is connected and send returns 503")
	modelTokenFile := flag.String("model-token-file", "", "modelserver token file; empty means read $REASSAY_MODEL_TOKEN, and if that is unset read <HOME>/.reassay/modelserver/token")
	owner := flag.String("owner", "", "registration name under the virtual root; defaults to the current OS user name")
	project := flag.String("project", "", "project name of the mount point; defaults to the base name of the world root")
	provider := flag.String("provider", firstNonEmpty(os.Getenv("REASSAY_PROVIDER"), os.Getenv("LLM_PROVIDER")), "model provider name; used when the send request omits it")
	modelName := flag.String("model-name", firstNonEmpty(os.Getenv("REASSAY_MODEL"), os.Getenv("LLM_MODEL")), "model name; used when the send request omits it")
	configurations := flag.String("configurations", filepath.Join(store.Home(), "configurations.json"), "configuration store path; defaults to configurations.json under $REASSAY_HOME or ~/.reassay; pass an empty string to disable configuration binding")
	personas := flag.String("personas", "", "personas and skills directory path; empty means <root>/.reassay/personas.json")
	allowIrreversible := flag.Bool("allow-irreversible", false, "allow irreversible operations without a checkpoint; defaults to false, which refuses them")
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

	modelToken := ""
	if *modelURL != "" {
		modelToken, err = readModelToken(*modelTokenFile)
		if err != nil {
			fail(err.Error())
		}
	}

	worldExecutor, err := executor.Open(executor.Config{
		Root: *root, Owner: *owner, Project: *project,
		AllowIrreversible: *allowIrreversible,
	})
	if err != nil {
		fail(err.Error())
	}

	server, err := mcpserver.New(mcpserver.Config{
		Root: *root, DB: *db,
		ModelURL: *modelURL, ModelToken: modelToken,
		Provider: *provider, Model: *modelName,
		ConfigurationsPath: *configurations,
		PersonasPath:       *personas,
		Executor:           worldExecutor,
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

	fmt.Printf("mcpserver listening on http://%s\n", listener.Addr())
	fmt.Printf("token file %s\n", filepath.Join(*root, world.StateDir, "token"))
	fmt.Printf("world %s\n", *root)
	if *modelURL == "" {
		fmt.Println("modelserver is not configured: send returns 503")
	} else {
		fmt.Printf("modelserver %s\n", *modelURL)
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}

func readModelToken(explicit string) (string, error) {
	if explicit != "" {
		raw, err := os.ReadFile(explicit)
		if err != nil {
			return "", fmt.Errorf("reading -model-token-file %s: %w", explicit, err)
		}
		return strings.TrimSpace(string(raw)), nil
	}
	if token := strings.TrimSpace(os.Getenv("REASSAY_MODEL_TOKEN")); token != "" {
		return token, nil
	}
	path := filepath.Join(modelserver.DefaultRoot(), "token")
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read modelserver token %s: %w; set $REASSAY_MODEL_TOKEN or point -model-token-file at it", path, err)
	}
	return strings.TrimSpace(string(raw)), nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, "mcpserver: "+strings.TrimSpace(message))
	os.Exit(1)
}
