// loopback.go 把「只监听回环」这条安全边界放在 host 包里，两个入口共用。
package host

import (
	"fmt"
	"net"
	"strings"
)

// RequireLoopback 只放行回环地址。
//
// 空 host（":8787"）、0.0.0.0、:: 都表示所有网卡，一律拒绝：这条 API 没有
// 认证，不该出现在局域网上，也不该靠「碰巧」安全。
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
