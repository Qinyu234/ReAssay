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
	addr := flag.String("addr", "127.0.0.1:8790", "监听地址（只允许回环）")
	root := flag.String("root", "", "状态目录；默认 ~/.reassay/modelserver（尊重 REASSAY_HOME）")
	seats := flag.Int("seats", 4, "每个厂商同时在飞的调用上限")
	setupDir := flag.String("setup", store.Home(), "注册与 BYOK 配置目录；默认 $REASSAY_HOME 或 ~/.reassay；传空字符串表示不用 BYOK")
	configurations := flag.String("configurations", filepath.Join(store.Home(), "configurations.json"), "配置库文件；默认 $REASSAY_HOME 或 ~/.reassay 下的 configurations.json")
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

	server, err := modelserver.New(modelserver.Config{
		Root:               *root,
		Seats:              *seats,
		SetupDir:           *setupDir,
		ConfigurationsPath: *configurations,
	})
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

	fmt.Printf("modelserver 监听 http://%s\n", listener.Addr())
	fmt.Printf("令牌文件 %s\n", filepath.Join(server.Root(), "token"))
	fmt.Printf("座位 %d / 厂商；状态目录 %s\n", *seats, server.Root())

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
