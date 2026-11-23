package auth

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

var tripwireGrant = regexp.MustCompile(`\bGrant\b`)
var tripwireWhitelist = map[string]string{
	"auth/auth.go":                 "Grant 自身的定义",
	"auth/auth_test.go":            "包内测试要构造根权限",
	"auth/external_test.go":        "包外测试示范用户侧调用",
	"auth/tripwire_test.go":        "绊线自己必须写下匹配样例；测试文件不进生产构建",
	"perm/perm.go":                 "perm 是 auth 的能力包装层，唯一生产调用点",
	"perm/perm_test.go":            "perm 的测试要构造能力与越界样例",
	"executor/operation.go":        "生产默认的每会话本地能力；唯一执行路径 Grant",
	"executor/permission_test.go":  "测试要构造能力与拒绝样例",
	"mcpserver/permission_test.go": "测试要构造能力与拒绝样例",
	"subagent/subagent_test.go":    "子代理测试要构造父能力与衰减样例",
}

func tripwireFind(source string) []string {
	var hits []string
	for i, line := range strings.Split(source, "\n") {
		if tripwireGrant.MatchString(line) {
			hits = append(hits, fmt.Sprintf("%d: %s", i+1, strings.TrimSpace(line)))
		}
	}
	return hits
}

func TestTripwireGrantReferences(t *testing.T) {
	_, file, _, _ := runtime.Caller(0)
	root := filepath.Dir(file)
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		if filepath.Dir(root) == root {
			t.Fatalf("从 %s 向上没找到 go.mod", file)
		}
		root = filepath.Dir(root)
	}
	for relative := range tripwireWhitelist {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(relative))); err != nil {
			t.Errorf("白名单条目 %q 的文件不存在：%v", relative, err)
		}
	}
	err := filepath.Walk(root, func(path string, _ os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative := strings.TrimPrefix(filepath.ToSlash(path), filepath.ToSlash(root)+"/")
		if _, ok := tripwireWhitelist[relative]; ok || !strings.HasSuffix(path, ".go") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, hit := range tripwireFind(string(source)) {
			t.Errorf("白名单之外的 Grant：%s:%s\n新增调用点必须在白名单里说明理由。", relative, hit)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("扫描失败：%v", err)
	}
}

func TestTripwireSelfTest(t *testing.T) {
	if hits := tripwireFind("auth.Grant(\"root\")\nvar escalate = auth.Grant\nauth.Attenuate(p)"); len(hits) != 2 {
		t.Fatalf("应只命中 2 行 Grant，实际命中：%v", hits)
	}
}
