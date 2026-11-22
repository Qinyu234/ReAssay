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

	"reassay/host"
	"reassay/setup"
	"reassay/shell"
)

func main() {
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
	addr := flags.String("addr", "127.0.0.1:0", "监听地址（只允许回环；端口 0 表示系统分配）")
	db := flags.String("db", "", "会话库地址，空串表示默认 SQLite")
	static := flags.String("static", "", "静态界面目录（可选，开发时用）")
	noBrowser := flags.Bool("no-browser", false, "只起服务并打印 URL，不打开浏览器")
	setupDir := flags.String("setup", "", "本地注册/BYOK 配置目录（可选；空 = <Home>/reassay）")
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
	server, err := host.Open(host.Config{Root: rootValue, DB: *db, StaticDir: *static, SetupDir: *setupDir})
	if err != nil {
		return err
	}
	defer server.Close()

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	baseURL := "http://" + listener.Addr().String()
	openURL := baseURL
	if setupStore, setupErr := setup.Open(*setupDir); setupErr == nil {
		if state, stateErr := setupStore.State(); stateErr == nil && !state.Registered {
			openURL = baseURL + "/?setup=1"
		}
	}
	fmt.Fprintf(out, "reassay listening on %s (root %s)\n", baseURL, rootValue)

	ctx, stop := signal.NotifyContext(parent, os.Interrupt)
	defer stop()

	if *noBrowser || os.Getenv("REASSAY_NO_BROWSER") != "" {
		fmt.Fprintf(out, "未打开浏览器（-no-browser 或 REASSAY_NO_BROWSER），请手动打开 %s\n", openURL)
	} else if how, err := shell.Open(ctx, openURL); err != nil {
		fmt.Fprintf(out, "没打开浏览器：%v\n请手动打开 %s\n", err, openURL)
	} else {
		fmt.Fprintf(out, "已用 %s 打开\n", how)
	}

	return host.Serve(ctx, server, listener)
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
