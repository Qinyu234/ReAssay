// Package localtoken 是回环服务共用的一把门：令牌从哪来、怎么校验。
//
// 它防的不是网络上的攻击者——服务只监听 127.0.0.1——而是同机的其它进程
// 顺手调它。所以令牌不需要长期保密，只需要「不是我发的就进不来」。
//
// 为什么单独一个包：modelserver 和 contextserver 是同一个形状的两扇门，令牌逻辑在
// 两处各写一遍，迟早会有一处忘记用常数时间比较、或者忘了 0600。
package localtoken

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Ensure 读已有令牌，没有就生成一个写下来。
//
// 令牌是**服务自己**的，不是用户的：它在 root/token，0600，跟着状态目录走。
// 已有令牌就复用——重启不该让已经配好的调用方失效。
func Ensure(root string) (string, error) {
	path := filepath.Join(root, "token")
	if raw, err := os.ReadFile(path); err == nil {
		if token := strings.TrimSpace(string(raw)); token != "" {
			return token, nil
		}
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("读令牌 %s 失败：%w", path, err)
	}
	var buf [32]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "", fmt.Errorf("生成令牌失败：%w", err)
	}
	token := hex.EncodeToString(buf[:])
	if err := os.WriteFile(path, []byte(token+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("写令牌 %s 失败：%w", path, err)
	}
	return token, nil
}

// Check 校验 `Authorization: Bearer <token>`。
//
// 常数时间比较：令牌比较不该因为「前几位对了」而快一点点。不区分「没带」
// 和「带错了」，两条都是 401。
func Check(r *http.Request, token string) bool {
	const prefix = "Bearer "
	header := r.Header.Get("Authorization")
	if !strings.HasPrefix(header, prefix) {
		return false
	}
	got := strings.TrimSpace(strings.TrimPrefix(header, prefix))
	return subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1
}
