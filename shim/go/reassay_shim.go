// Package reassayshim provides the zero-dependency Go stdlib shim (local Windows & Linux).
package reassayshim

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"sync/atomic"
	"time"
)

var nextReqID uint64

type rpcRequest struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      uint64    `json:"id"`
	Method  string    `json:"method"`
	Params  rpcParams `json:"params"`
}

type rpcParams struct {
	Name      string         `json:"name"`
	Token     string         `json:"token"`
	Arguments map[string]any `json:"arguments"`
}

type rpcResponse struct {
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
	Result *struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	} `json:"result"`
}

func reqEnv(key string) (string, error) {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return "", fmt.Errorf("missing required environment variable: %s", key)
	}
	return val, nil
}

func callTool(name string, args map[string]any) (string, error) {
	addr, err := reqEnv("REASSAY_BRIDGE_ADDR")
	if err != nil {
		return "", err
	}
	token, err := reqEnv("REASSAY_BRIDGE_TOKEN")
	if err != nil {
		return "", err
	}
	req := rpcRequest{
		JSONRPC: "2.0",
		ID:      atomic.AddUint64(&nextReqID, 1),
		Method:  "tools/call",
		Params: rpcParams{
			Name:      name,
			Token:     token,
			Arguments: args,
		},
	}
	raw, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	conn, err := net.DialTimeout("tcp", addr, 30*time.Second)
	if err != nil {
		return "", err
	}
	defer conn.Close()

	if _, err := conn.Write(append(raw, '\n')); err != nil {
		return "", err
	}
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		return "", err
	}
	var resp rpcResponse
	if err := json.Unmarshal(line, &resp); err != nil {
		return "", err
	}
	if resp.Error != nil {
		return "", errors.New(resp.Error.Message)
	}
	text := ""
	if resp.Result != nil && len(resp.Result.Content) > 0 {
		text = resp.Result.Content[0].Text
	}
	if resp.Result != nil && resp.Result.IsError {
		if text == "" {
			return "", fmt.Errorf("execution failed in %q", name)
		}
		return "", errors.New(text)
	}
	return text, nil
}

func withSnap(args map[string]any) (map[string]any, error) {
	snap, err := reqEnv("REASSAY_BASE_SNAP_ID")
	if err != nil {
		return nil, err
	}
	args["base_snap_id"] = snap
	return args, nil
}

func Cat(path string, startLine, endLine int) (string, error) {
	args, err := withSnap(map[string]any{"path": path})
	if err != nil {
		return "", err
	}
	if startLine > 0 {
		args["start_line"] = startLine
	}
	if endLine > 0 {
		args["end_line"] = endLine
	}
	return callTool("cat", args)
}

func Ls(dirPath string) (string, error) {
	args, err := withSnap(map[string]any{"dir_path": dirPath})
	if err != nil {
		return "", err
	}
	return callTool("ls", args)
}

func Grep(dirPath, pattern string, limit int) (string, error) {
	args, err := withSnap(map[string]any{"dir_path": dirPath, "pattern": pattern, "limit": limit})
	if err != nil {
		return "", err
	}
	return callTool("grep", args)
}

func Diff(snapA, snapB, path string) (string, error) {
	args := map[string]any{"snap_a": snapA, "snap_b": snapB}
	if path != "" {
		args["path"] = path
	}
	return callTool("diff", args)
}

func Sed(path string, startLine, endLine int, newText string) (string, error) {
	args, err := withSnap(map[string]any{
		"path":       path,
		"start_line": startLine,
		"end_line":   endLine,
		"new_text":   newText,
	})
	if err != nil {
		return "", err
	}
	return callTool("sed", args)
}

func Rm(path string) (string, error) {
	args, err := withSnap(map[string]any{"path": path})
	if err != nil {
		return "", err
	}
	return callTool("rm", args)
}

func RmRestore(path, preSHA256 string) (string, error) {
	args, err := withSnap(map[string]any{"path": path, "pre_sha256": preSHA256})
	if err != nil {
		return "", err
	}
	return callTool("rm_restore", args)
}

func Mv(src, dst string) (string, error) {
	args, err := withSnap(map[string]any{"src": src, "dst": dst})
	if err != nil {
		return "", err
	}
	return callTool("mv", args)
}

func Mkdir(dirPath string) (string, error) {
	args, err := withSnap(map[string]any{"dir_path": dirPath})
	if err != nil {
		return "", err
	}
	return callTool("mkdir", args)
}

func Rmdir(dirPath string) (string, error) {
	args, err := withSnap(map[string]any{"dir_path": dirPath})
	if err != nil {
		return "", err
	}
	return callTool("rmdir", args)
}

func Curl(url string, headOnly bool) (string, error) {
	method := "GET"
	if headOnly {
		method = "HEAD"
	}
	return callTool("curl", map[string]any{"url": url, "method": method})
}

func Bash(script string) (string, error) {
	args, err := withSnap(map[string]any{"script": script})
	if err != nil {
		return "", err
	}
	return callTool("bash", args)
}

func ExecBlocked(_ ...string) error {
	return errors.New("raw OS process spawn is forbidden in Run Plane; rewrite using reassayshim.{Bash, Cat, Ls, Grep, Sed, Mv, Rm, Mkdir, Rmdir, Curl}")
}
