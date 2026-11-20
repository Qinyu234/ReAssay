// hostd 是只读 Host API 的可执行入口。
//
// 只监听回环：这条 API 没有认证，绝不能落到别的机器上。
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
	"strings"
	"time"

	"reassay/host"
)

func main() {
	root := flag.String("root", ".", "工作区根")
	addr := flag.String("addr", "127.0.0.1:8787", "监听地址（只允许回环）")
	db := flag.String("db", "", "会话库地址，空串表示默认 SQLite")
	static := flag.String("static", "", "静态界面目录（可选）")
	flag.Parse()

	if err := run(*root, *addr, *db, *static); err != nil {
		fmt.Fprintln(os.Stderr, "hostd:", err)
		os.Exit(1)
	}
}

func run(root, addr, db, static string) error {
	if err := requireLoopback(addr); err != nil {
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
	fmt.Printf("hostd listening on http://%s (root %s)\n", listener.Addr(), root)

	httpServer := &http.Server{
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	served := make(chan error, 1)
	go func() { served <- httpServer.Serve(listener) }()

	select {
	case err := <-served:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	// SSE 是长连接，Shutdown 自己不会结束它们。先让 host 关掉事件订阅
	// （Close 会关闭 hub、停掉轮询），Shutdown 才等得到 handler 退出。
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	closed := make(chan error, 1)
	go func() { closed <- httpServer.Shutdown(shutdown) }()
	closeErr := server.Close()
	if err := <-closed; err != nil {
		return err
	}
	return closeErr
}

// requireLoopback 只放行回环地址。
//
// 空 host（":8787"）、0.0.0.0、:: 都表示所有网卡，一律拒绝：没有认证的 API
// 不该出现在局域网上，也不该靠「碰巧」安全。
func requireLoopback(addr string) error {
	hostname, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("地址 %q 不合法：%w", addr, err)
	}
	if strings.EqualFold(hostname, "localhost") {
		return nil
	}
	ip := net.ParseIP(hostname)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("拒绝监听非回环地址 %q：hostd 只服务 127.0.0.1 / ::1 / localhost", addr)
	}
	return nil
}
