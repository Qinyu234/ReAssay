// Command contextserver 起上下文微服务：从会话推导「模型这次该看见什么」，并把它变成执行。
//
//	contextserver -root .                                           # 只推导上下文，不执行（/v1/exec 回 503）
//	contextserver -root . -model http://127.0.0.1:8790               # 也驱动执行
//	contextserver -root . -addr 127.0.0.1:0                          # 随机端口（脚本里跑）
//
// 它只允许回环地址。它读写的是**这个工程**：世界、链、会话库都在 root 下面。
// 执行走 agent 与 FS manager；模型调用走 modelserver，令牌不落在 contextserver 的启动行里。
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

	"reassay/contextserver"
	"reassay/modelserver"
	"reassay/world"
)

func main() {
	root := flag.String("root", ".", "世界根（这个工程）")
	addr := flag.String("addr", "127.0.0.1:8791", "监听地址（只允许回环）")
	db := flag.String("db", "", "会话库地址；空表示默认 SQLite")
	modelURL := flag.String("model", "", "modelserver 地址（例如 http://127.0.0.1:8790）；空表示不接模型，/v1/exec 回 503")
	modelTokenFile := flag.String("model-token-file", "", "modelserver 令牌文件；空表示读 $REASSAY_MODEL_TOKEN，再没有就读 <HOME>/.reassay/modelserver/token")
	owner := flag.String("owner", "", "虚拟根下的注册名；默认当前操作系统用户名")
	project := flag.String("project", "", "挂载点的项目名；默认世界根的 base name")
	provider := flag.String("provider", firstNonEmpty(os.Getenv("REASSAY_PROVIDER"), os.Getenv("LLM_PROVIDER")), "模型厂商名；/v1/exec 请求里没写时用它")
	modelName := flag.String("model-name", firstNonEmpty(os.Getenv("REASSAY_MODEL"), os.Getenv("LLM_MODEL")), "模型名；/v1/exec 请求里没写时用它")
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

	server, err := contextserver.New(contextserver.Config{
		Root: *root, DB: *db,
		ModelURL: *modelURL, ModelToken: modelToken,
		Provider: *provider, Model: *modelName,
		Owner: *owner, Project: *project,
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

	fmt.Printf("contextserver 监听 http://%s\n", listener.Addr())
	fmt.Printf("令牌文件 %s\n", filepath.Join(*root, world.StateDir, "token"))
	fmt.Printf("世界 %s\n", *root)
	if *modelURL == "" {
		fmt.Println("modelserver 未配置：/v1/exec 会回 503")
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

// readModelToken 决定用哪个 modelserver 令牌。
//
//	显式 -model-token-file   → 读那个文件
//	$REASSAY_MODEL_TOKEN     → 用它（部署时把令牌放进环境，不落盘）
//	以上都没有               → <modelserver 默认根>/token（modelserver 启动时生成的）
//
// 读不到就启动失败：一个带空令牌的 contextserver 只会在第一次 /v1/exec 时收到
// 401，把「没配好」拖到运行中更难查。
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
	fmt.Fprintln(os.Stderr, "contextserver: "+strings.TrimSpace(message))
	os.Exit(1)
}
