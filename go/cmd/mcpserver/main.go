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
	root := flag.String("root", ".", "世界根（这个工程）")
	addr := flag.String("addr", "127.0.0.1:8791", "监听地址（只允许回环）")
	db := flag.String("db", "", "会话库地址；空表示默认 SQLite")
	modelURL := flag.String("model", "", "modelserver 地址（例如 http://127.0.0.1:8790）；空表示不接模型，send 回 503")
	modelTokenFile := flag.String("model-token-file", "", "modelserver 令牌文件；空表示读 $REASSAY_MODEL_TOKEN，再没有就读 <HOME>/.reassay/modelserver/token")
	owner := flag.String("owner", "", "虚拟根下的注册名；默认当前操作系统用户名")
	project := flag.String("project", "", "挂载点的项目名；默认世界根的 base name")
	provider := flag.String("provider", firstNonEmpty(os.Getenv("REASSAY_PROVIDER"), os.Getenv("LLM_PROVIDER")), "模型厂商名；send 请求里没写时用它")
	modelName := flag.String("model-name", firstNonEmpty(os.Getenv("REASSAY_MODEL"), os.Getenv("LLM_MODEL")), "模型名；send 请求里没写时用它")
	configurations := flag.String("configurations", filepath.Join(store.Home(), "configurations.json"), "configuration 存储路径；默认 $REASSAY_HOME 或 ~/.reassay 下的 configurations.json；传空字符串表示禁用配置绑定")
	personas := flag.String("personas", "", "人格与技能目录路径；空表示 <root>/.reassay/personas.json")
	allowIrreversible := flag.Bool("allow-irreversible", false, "允许执行没有检查点的不可逆操作；默认 false，会拒绝这类操作")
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
		fail("监听失败：" + err.Error())
	}
	httpServer := &http.Server{Handler: server.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := httpServer.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			fail("服务停了：" + err.Error())
		}
	}()

	fmt.Printf("mcpserver 监听 http://%s\n", listener.Addr())
	fmt.Printf("令牌文件 %s\n", filepath.Join(*root, world.StateDir, "token"))
	fmt.Printf("世界 %s\n", *root)
	if *modelURL == "" {
		fmt.Println("modelserver 未配置：send 会回 503")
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
			return "", fmt.Errorf("读 -model-token-file %s：%w", explicit, err)
		}
		return strings.TrimSpace(string(raw)), nil
	}
	if token := strings.TrimSpace(os.Getenv("REASSAY_MODEL_TOKEN")); token != "" {
		return token, nil
	}
	path := filepath.Join(modelserver.DefaultRoot(), "token")
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("读 modelserver 令牌 %s 失败：%w；可以设 $REASSAY_MODEL_TOKEN 或用 -model-token-file 指过去", path, err)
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
