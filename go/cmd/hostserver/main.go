// hostserver 是只读 Host API 的可执行入口，开发时用：固定端口、不弹浏览器。
//
// 分发给用户的是 cmd/reassay；两者共用 host.Serve 与 host.RequireLoopback。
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
	root := flag.String("root", ".", "工作区根")
	addr := flag.String("addr", "127.0.0.1:8787", "监听地址（只允许回环）")
	db := flag.String("db", "", "会话库地址，空串表示默认 SQLite")
	static := flag.String("static", "", "静态界面目录（可选）")
	flag.Parse()

	if err := run(*root, *addr, *db, *static); err != nil {
		fmt.Fprintln(os.Stderr, "hostserver:", err)
		os.Exit(1)
	}
}

func run(root, addr, db, static string) error {
	if err := host.RequireLoopback(addr); err != nil {
		return err
	}
	server, err := host.Open(host.Config{Root: root, DB: db, StaticDir: static})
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
