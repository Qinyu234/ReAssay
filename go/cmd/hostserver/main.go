package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"

	"reassay/host"
)

func main() {
	root := flag.String("root", ".", "世界根")
	addr := flag.String("addr", "127.0.0.1:8787", "监听地址（只允许回环）")
	db := flag.String("db", "", "会话库地址，空串表示默认 SQLite")
	static := flag.String("static", "", "静态界面目录（可选）")
	setupDir := flag.String("setup", "", "本地注册/BYOK 配置目录（可选；空 = <Home>/reassay）")
	mcpURL := flag.String("mcp", "", "MCP 服务地址（例如 http://127.0.0.1:8788）")
	mcpToken := flag.String("mcp-token", "", "MCP 服务 Bearer token")
	mcpTokenFile := flag.String("mcp-token-file", "", "MCP token 文件（-mcp-token 为空时读取；优先于空 token）")
	flag.Parse()

	if err := run(*root, *addr, *db, *static, *setupDir, *mcpURL, *mcpToken, *mcpTokenFile); err != nil {
		fmt.Fprintln(os.Stderr, "hostserver:", err)
		os.Exit(1)
	}
}

func run(root, addr, db, static, setupDir, mcpURL, mcpToken, mcpTokenFile string) error {
	if err := host.RequireLoopback(addr); err != nil {
		return err
	}
	server, err := host.Open(host.Config{
		Root: root, DB: db, StaticDir: static, SetupDir: setupDir,
		MCPURL: mcpURL, MCPToken: mcpToken, MCPTokenFile: mcpTokenFile,
	})
	if err != nil {
		return err
	}
	defer server.Close()

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	fmt.Printf("hostserver listening on http://%s (root %s)\n", listener.Addr(), root)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	return host.Serve(ctx, server, listener)
}
