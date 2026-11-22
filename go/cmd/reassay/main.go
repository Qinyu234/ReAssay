// reassay 是分发给用户的入口：起 Host，再用系统浏览器以应用窗口打开界面。
//
// 壳里没有 GUI 代码：界面仍然由 host 从 //go:embed 的 go/web 提供。开发时
// 用 cmd/hostserver（固定端口、不弹浏览器）；这里默认 127.0.0.1:0，避免端口冲突。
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
	"reassay/shell"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "reassay:", err)
		os.Exit(1)
	}
}

// run 是 main 的全部逻辑，测试直接调它；浏览器开关由 -no-browser 控制。
func run(args []string, out io.Writer) error {
	return runContext(context.Background(), args, out)
}

// runContext 让测试用取消 context 代替 Ctrl-C 来停服务。
func runContext(parent context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("reassay", flag.ContinueOnError)
	flags.SetOutput(out)
	root := flags.String("root", ".", "工作区根")
	addr := flags.String("addr", "127.0.0.1:0", "监听地址（只允许回环；端口 0 表示系统分配）")
	db := flags.String("db", "", "会话库地址，空串表示默认 SQLite")
	static := flags.String("static", "", "静态界面目录（可选，开发时用）")
	noBrowser := flags.Bool("no-browser", false, "只起服务并打印 URL，不打开浏览器")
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
	server, err := host.Open(host.Config{Root: *root, DB: *db, StaticDir: *static})
	if err != nil {
		return err
	}
	defer server.Close()

	// 先监听再拼 URL：-addr 带端口 0 时，只有 listener 知道实际端口。
	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		return err
	}
	url := "http://" + listener.Addr().String()
	fmt.Fprintf(out, "reassay listening on %s (root %s)\n", url, *root)

	ctx, stop := signal.NotifyContext(parent, os.Interrupt)
	defer stop()

	if *noBrowser || os.Getenv("REASSAY_NO_BROWSER") != "" {
		fmt.Fprintf(out, "未打开浏览器（-no-browser 或 REASSAY_NO_BROWSER），请手动打开 %s\n", url)
	} else if how, err := shell.Open(ctx, url); err != nil {
		// 壳打不开不是服务的失败：URL 已经打印，用户仍可手动打开。
		fmt.Fprintf(out, "没打开浏览器：%v\n请手动打开 %s\n", err, url)
	} else {
		fmt.Fprintf(out, "已用 %s 打开\n", how)
	}

	return host.Serve(ctx, server, listener)
}
