// serve.go 是两个入口共用的 HTTP 生命周期：起服务、等取消、按 SSE 的脾气收尾。
package host

import (
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

// Serve 在 listener 上服务，直到 ctx 取消或 Serve 返回错误。
//
// SSE 是长连接，Shutdown 自己不会结束它们。先 Close 让 host 关掉事件订阅
// （关闭 hub、停掉轮询），Shutdown 才等得到 handler 退出；这个顺序不能反。
func Serve(ctx context.Context, server *Server, listener net.Listener) error {
	httpServer := &http.Server{
		Handler:           server.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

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
