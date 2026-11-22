// Command contextd 起上下文微服务：装配「模型这次该看见什么」，并记下它读过什么。
//
//	contextd -root .                      # 监听 127.0.0.1:8791
//	contextd -root . -addr 127.0.0.1:0    # 随机端口（脚本里跑）
//
// 它只允许回环地址。它读写的是**这个工程**：世界、链、会话库都在 root 下面。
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

	"reassay/contextd"
	"reassay/world"
)

func main() {
	root := flag.String("root", ".", "世界根（这个工程）")
	addr := flag.String("addr", "127.0.0.1:8791", "监听地址（只允许回环）")
	db := flag.String("db", "", "会话库地址；空表示默认 SQLite")
	flag.Parse()

	host, _, err := net.SplitHostPort(*addr)
	if err != nil {
		fail("地址读不出来：" + err.Error())
	}
	if host != "" && host != "localhost" {
		ip := net.ParseIP(host)
		if ip == nil || !ip.IsLoopback() {
			fail(fmt.Sprintf("%s 不是回环地址：这个服务只监听本机", host))
		}
	}

	server, err := contextd.New(contextd.Config{Root: *root, DB: *db})
	if err != nil {
		fail(err.Error())
	}
	defer server.Close()

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		fail("监听失败：" + err.Error())
	}
	httpServer := &http.Server{Handler: server.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := httpServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fail("服务停了：" + err.Error())
		}
	}()

	fmt.Printf("contextd 监听 http://%s\n", listener.Addr())
	fmt.Printf("令牌文件 %s\n", filepath.Join(*root, world.StateDir, "token"))
	fmt.Printf("世界 %s\n", *root)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}

func fail(message string) {
	fmt.Fprintln(os.Stderr, "contextd: "+strings.TrimSpace(message))
	os.Exit(1)
}
