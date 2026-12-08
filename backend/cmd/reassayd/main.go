package main

import (
	"context"
	"crypto/rand"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/reassay/reassay/internal/gateway"
)

const exitCodeBootFailure = 1

const bindHost = "127.0.0.1"

const listeningPrefix = "listening on " + bindHost + ":"

type config struct {
	port int

	logLevel slog.Level

	dataDir string
	devSeed devSeedConfig
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	cfg, err := parseConfig(args, stderr)
	if err != nil {
		return exitCodeBootFailure
	}
	logger := slog.New(slog.NewJSONHandler(stderr, &slog.HandlerOptions{Level: cfg.logLevel}))

	ln, err := net.Listen("tcp", fmt.Sprintf("%s:%d", bindHost, cfg.port))
	if err != nil {
		logger.Error("bind failed", "err", err, "host", bindHost, "port", cfg.port)
		return exitCodeBootFailure
	}
	port := ln.Addr().(*net.TCPAddr).Port

	token, err := gateway.NewAdminToken(rand.Reader)
	if err != nil {
		logger.Error("admin token mint failed", "err", err)
		_ = ln.Close()
		return exitCodeBootFailure
	}

	backend := gateway.Backend(gateway.NullBackend{})
	var closeStore func() error
	if cfg.dataDir != "" {
		ctx := context.Background()
		sb, closeFn, err := openStoreBackend(ctx, cfg.dataDir, cfg.devSeed, logger)
		if err != nil {
			logger.Error("store backend failed", "err", err, "data_dir", cfg.dataDir)
			_ = ln.Close()
			return exitCodeBootFailure
		}
		backend = sb
		closeStore = closeFn
	}
	if closeStore != nil {
		defer func() { _ = closeStore() }()
	}

	srv, err := gateway.New(gateway.Options{
		Backend: backend,
		Admin:   token,
		Port:    port,
		Logger:  logger,
		Now:     time.Now,
	})
	if err != nil {
		logger.Error("gateway construction failed", "err", err)
		_ = ln.Close()
		return exitCodeBootFailure
	}
	if sb, ok := backend.(*storeBackend); ok {
		sb.SetHub(srv.Hub())
	}

	fmt.Fprintf(stdout, "%s%d\n", listeningPrefix, port)
	emitTokenOnce(stderr, token, port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Serve(ctx, ln); err != nil {
		logger.Error("gateway exited with an error", "err", err)
		return exitCodeBootFailure
	}
	logger.Info("gateway stopped")
	return 0
}

func parseConfig(args []string, stderr io.Writer) (config, error) {
	fs := flag.NewFlagSet("reassayd", flag.ContinueOnError)
	fs.SetOutput(stderr)
	port := fs.Int("port", 0, "loopback port to bind (0 = ephemeral)")
	level := fs.String("log-level", "info", "log level: debug, info, warn, error")
	dataDir := fs.String("data-dir", "", "data directory for SQLite store (env REASSAY_DATA_DIR also accepted)")
	devSeed := fs.Bool("dev-seed", false, "ensure a default dev workspace + live root after bootstrap (requires --data-dir)")
	devWpID := fs.String("dev-wp-id", defaultDevWpID, "workspace id for --dev-seed")
	devMount := fs.String("dev-mount", defaultDevMount, "mount_path for --dev-seed live root")
	devHost := fs.String("dev-host", "", "host_path for --dev-seed live root (default: data-dir)")
	if err := fs.Parse(args); err != nil {
		return config{}, err
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "reassayd: unexpected argument %q\n", fs.Arg(0))
		return config{}, fmt.Errorf("unexpected argument")
	}
	if *port < 0 || *port > 65535 {
		fmt.Fprintf(stderr, "reassayd: port %d is outside 0..65535\n", *port)
		return config{}, fmt.Errorf("invalid port")
	}
	var lvl slog.Level
	if err := lvl.UnmarshalText([]byte(*level)); err != nil {
		fmt.Fprintf(stderr, "reassayd: unknown log level %q\n", *level)
		return config{}, err
	}
	dir := strings.TrimSpace(*dataDir)
	if dir == "" {
		dir = strings.TrimSpace(os.Getenv("REASSAY_DATA_DIR"))
	}
	seedOn := *devSeed || strings.TrimSpace(os.Getenv("REASSAY_DEV_SEED")) == "1"
	if seedOn && dir == "" {
		fmt.Fprintln(stderr, "reassayd: --dev-seed requires --data-dir or REASSAY_DATA_DIR")
		return config{}, fmt.Errorf("dev-seed without data-dir")
	}
	seed := devSeedConfig{
		Enabled:   seedOn,
		WpID:      strings.TrimSpace(*devWpID),
		MountPath: strings.TrimSpace(*devMount),
		HostPath:  strings.TrimSpace(*devHost),
	}
	return config{port: *port, logLevel: lvl, dataDir: dir, devSeed: seed}, nil
}

func emitTokenOnce(stderr io.Writer, token gateway.AdminToken, port int) {
	fmt.Fprintf(stderr, "\n  ReAssay gateway ready on http://%s:%d\n", bindHost, port)
	fmt.Fprintf(stderr, "  admin token (human plane, shown ONCE): %s\n", token.String())
	fmt.Fprintf(stderr, "  POST  http://%s:%d/rpc         (JSON-RPC 2.0)\n", bindHost, port)
	fmt.Fprintf(stderr, "  GET   http://%s:%d/rpc/events  (SSE notifications)\n", bindHost, port)
	fmt.Fprintf(stderr, "  GET   http://%s:%d/healthz     (liveness)\n\n", bindHost, port)
}
