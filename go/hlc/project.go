package hlc

// 工程的时钟怎么打开：节点标识与状态都落在 .reassay 下。
//
// 放在这个包里而不是上面某层：节点标识是时钟身份的一部分，谁开时钟谁就该
// 拿到同一个身份。两处各自生成随机 id 会让「换进程」变成「换设备」。

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Open 打开一个工程的时钟：节点标识读 <stateDir>/node（没有就生成一次），
// 时钟状态读 <stateDir>/hlc.json。
//
// 节点标识必须稳定：跨设备比较逻辑戳时，节点名是打破并列的最后一级。用随机
// 数而不是主机名——同一台机器上两个工程、或者换了主机名，都不该改变身份。
func Open(stateDir string) (*Clock, error) {
	node, err := NodeID(stateDir)
	if err != nil {
		return nil, err
	}
	return New(node, filepath.Join(stateDir, "hlc.json"))
}

// NodeID 读（或第一次生成）这个工程的节点标识。
func NodeID(stateDir string) (string, error) {
	path := filepath.Join(stateDir, "node")
	data, err := os.ReadFile(path)
	if err == nil {
		if id := strings.TrimSpace(string(data)); id != "" {
			return id, nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	if err := os.MkdirAll(stateDir, 0o755); err != nil {
		return "", err
	}
	id, err := randomID()
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(path, []byte(id+"\n"), 0o600); err != nil {
		return "", err
	}
	return id, nil
}

func randomID() (string, error) {
	var raw [6]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", fmt.Errorf("hlc: 生成节点标识：%w", err)
	}
	return hex.EncodeToString(raw[:]), nil
}
