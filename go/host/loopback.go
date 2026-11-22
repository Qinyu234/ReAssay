package host

import (
	"fmt"
	"net"
	"strings"
)

func RequireLoopback(addr string) error {
	hostname, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("地址 %q 不合法：%w", addr, err)
	}
	if strings.EqualFold(hostname, "localhost") {
		return nil
	}
	ip := net.ParseIP(hostname)
	if ip == nil || !ip.IsLoopback() {
		return fmt.Errorf("拒绝监听非回环地址 %q：只服务 127.0.0.1 / ::1 / localhost", addr)
	}
	return nil
}
