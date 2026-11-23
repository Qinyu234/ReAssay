package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"

	"reassay/desktop"
	"reassay/host"
	"reassay/setup"
	"reassay/shell"
	"reassay/web"
)

func main() {
	runtime.LockOSThread()
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "reassay:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	return runContext(context.Background(), args, out)
}

func runContext(parent context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("reassay", flag.ContinueOnError)
	flags.SetOutput(out)
	root := flags.String("root", ".", "世界根")
	addr := flags.String("addr", "127.0.0.1:0", "监听地址（只用于 -browser / -no-browser；只允许回环）")
	db := flags.String("db", "", "会话库地址，空串表示默认 SQLite")
	static := flags.String("static", "", "静态界面目录（可选，开发时用）")
	noBrowser := flags.Bool("no-browser", false, "只起服务并打印 URL，不打开窗口")
	browser := flags.Bool("browser", false, "用系统浏览器打开回环地址（调试/兜底）")
	setupDir := flags.String("setup", "", "本地注册/BYOK 配置目录（可选；空 = <Home>/reassay）")
	mcpURL := flags.String("mcp", "", "MCP 服务地址（例如 http://127.0.0.1:8788）")
	mcpToken := flags.String("mcp-token", "", "MCP 服务 Bearer token")
	mcpTokenFile := flags.String("mcp-token-file", "", "MCP token 文件（-mcp-token 为空时读取；优先于空 token）")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("多余的参数：%v", flags.Args())
	}

	if err := host.RequireLoopback(*addr); err != nil {
		return err
	}
	rootValue := resolveRoot(*root, *setupDir)
	server, err := host.Open(host.Config{
		Root: rootValue, DB: *db, StaticDir: *static, SetupDir: *setupDir,
		MCPURL: *mcpURL, MCPToken: *mcpToken, MCPTokenFile: *mcpTokenFile,
	})
	if err != nil {
		return err
	}
	defer server.Close()

	dataDir := ""
	if setupStore, setupErr := setup.Open(*setupDir); setupErr == nil {
		dataDir = filepath.Join(setupStore.Dir(), "webview2")
	}

	ctx, stop := signal.NotifyContext(parent, os.Interrupt)
	defer stop()

	if *noBrowser || os.Getenv("REASSAY_NO_BROWSER") != "" {
		return serveLoopback(ctx, out, server, *addr, *setupDir, rootValue, false)
	}

	if !*browser {
		fmt.Fprintf(out, "reassay desktop (root %s)\n", rootValue)
		err := desktop.Run(desktop.Config{
			Title:   "ReAssay",
			Width:   1200,
			Height:  760,
			DataDir: dataDir,
			Assets:  web.FS,
			Handler: server.Handler(),
		})
		if err == nil {
			return nil
		}
		fmt.Fprintf(out, "原生窗口不可用：%v；回退到 loopback + 系统浏览器\n", err)
	} else {
		fmt.Fprintln(out, "浏览器模式（-browser）")
	}

	return serveLoopback(ctx, out, server, *addr, *setupDir, rootValue, true)
}

func serveLoopback(ctx context.Context, out io.Writer, server *host.Server, addr, setupDir, rootValue string, open bool) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	baseURL := "http://" + listener.Addr().String()
	openURL := baseURL
	if store, storeErr := setup.Open(setupDir); storeErr == nil {
		if state, stateErr := store.State(); stateErr == nil && !state.Registered {
			openURL = baseURL + "/?setup=1"
		}
	}
	fmt.Fprintf(out, "reassay listening on %s (root %s)\n", baseURL, rootValue)

	serveCtx, cancelServe := context.WithCancel(ctx)
	defer cancelServe()
	serveDone := make(chan struct{})
	var serveErr error
	go func() {
		serveErr = host.Serve(serveCtx, server, listener)
		close(serveDone)
	}()

	if open {
		if how, openErr := shell.Open(ctx, openURL); openErr != nil {
			fmt.Fprintf(out, "没打开浏览器：%v\n请手动打开 %s\n", openErr, openURL)
		} else {
			fmt.Fprintf(out, "已用 %s 打开\n", how)
		}
	} else {
		fmt.Fprintf(out, "未打开窗口（-no-browser 或 REASSAY_NO_BROWSER），请手动打开 %s\n", openURL)
	}

	<-serveDone
	return serveErr
}

func resolveRoot(root, setupDir string) string {
	if root != "." {
		return root
	}
	store, err := setup.Open(setupDir)
	if err != nil {
		return root
	}
	state, err := store.State()
	if err != nil || state.Profile == nil || state.Profile.Workspace == "" {
		return root
	}
	info, err := os.Stat(state.Profile.Workspace)
	if err != nil || !info.IsDir() {
		return root
	}
	return state.Profile.Workspace
}
