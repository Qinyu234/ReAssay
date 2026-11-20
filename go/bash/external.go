package bash

// 外部程序：cargo/go/npm/python/git… 这些不能逐条拦截（它们自己就是编译器、
// 包管理器、版本库）。做法是「前后两张快照 + diff 补账」：跑之前把世界拍一张
// 快照（字节进对象库），跑完再拍一张，变动的每个文件补成一条带逆元的指令。
//
// 代价：一次命令要把世界读一遍。世界大就慢，所以有上限，不会悄悄不记账。

import (
	"context"
	"errors"
	"fmt"
	"os"
	osexec "os/exec"
	"path/filepath"
	"strings"

	"reassay/world"
)

// maxExternalFiles 是外部命令能记账的世界规模上限。超过就拒绝，而不是
// 跑完之后悄悄丢掉逆元。
const maxExternalFiles = 5000

// defaultPrograms 是默认白名单。它是「能跑」的名单，不是「安全」的名单：
// 白名单里的程序可以读写世界里的任何文件，改动会被记成指令。
var defaultPrograms = map[string]bool{
	"cargo": true, "rustc": true, "rustup": true,
	"go": true, "gofmt": true,
	"node": true, "npm": true, "npx": true, "pnpm": true, "yarn": true, "bun": true, "deno": true,
	"python": true, "python3": true, "py": true, "pip": true, "pip3": true, "uv": true, "pytest": true,
	"git":  true,
	"java": true, "javac": true, "jar": true, "mvn": true, "gradle": true,
	"dotnet": true, "swift": true, "kotlinc": true,
	"gcc": true, "g++": true, "clang": true, "make": true, "cmake": true,
	"curl": true,
}

// externalArgs 判断一段 token 是不是外部程序调用；是就返回 argv 和环境前缀。
//
// 只认第一个词：`go test ./...` 可以，`go test && echo ok` 也行——&& 在
// 解析层就拆成两个原子了。`./app` 也算。`NAME=value cmd` 的前缀照 bash：
// 只在后面确实是白名单程序时才当环境变量，否则就是一句认不出的命令。
func externalArgs(tokens []Token) ([]string, []string, bool) {
	args, err := words(tokens)
	if err != nil || len(args) == 0 {
		return nil, nil, false
	}
	index := 0
	for index < len(args) && isAssignment(args[index]) {
		index++
	}
	if index == len(args) || !isProgram(args[index]) {
		return nil, nil, false
	}
	env := append([]string(nil), args[:index]...)
	return args[index:], env, true
}

// isProgram 是白名单本身：能跑的程序名，或者世界里的可执行文件。
func isProgram(name string) bool {
	if defaultPrograms[name] {
		return true
	}
	return strings.HasPrefix(name, "./") && len(name) > 2
}

// isAssignment 认 `NAME=value`（value 可以为空）。
func isAssignment(word string) bool {
	name, _, ok := strings.Cut(word, "=")
	if !ok || name == "" {
		return false
	}
	for index, r := range name {
		letter := r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r == '_'
		if index == 0 && !letter {
			return false
		}
		if !letter && !(r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// childEnv 是外部程序的环境：继承本进程，临时目录换到状态目录下。
//
// 临时目录放进 .reassay/tmp：点开头，所以在世界之外（不进快照、不进链），
// 但和外部的临时目录保持距离——本机的沙箱会拒掉系统临时目录的写入，
// 编译器一写不进缓存就失败。命令行上的 NAME=value 覆盖它。
func childEnv(w *world.World, extra []string) []string {
	scratch := filepath.Join(w.State(), "tmp")
	if err := os.MkdirAll(scratch, 0o755); err != nil {
		scratch = ""
	}
	overrides := map[string]string{}
	if scratch != "" {
		overrides["TMP"], overrides["TEMP"], overrides["TMPDIR"] = scratch, scratch, scratch
	}
	for _, item := range extra {
		name, value, ok := strings.Cut(item, "=")
		if ok {
			overrides[name] = value
		}
	}

	env := make([]string, 0, len(os.Environ())+len(overrides))
	for _, item := range os.Environ() {
		name, _, ok := strings.Cut(item, "=")
		if ok {
			if _, replaced := overrides[strings.ToUpper(name)]; replaced {
				continue
			}
		}
		env = append(env, item)
	}
	for name, value := range overrides {
		env = append(env, name+"="+value)
	}
	return env
}

// runExternal 跑一个外部程序，返回它的输出、退出码和补出来的指令对。
//
// 它在视角目录里跑（和 bash 一样），但改动是按世界根记的：快照从头到尾都是
// 整个世界的。入链由调用方做：同一次工具调用的几个原子要共用一个 group。
func runExternal(ctx context.Context, w *world.World, cwd string, args, env []string) (string, int, []world.Pair, error) {
	before, err := w.Capture()
	if err != nil {
		return "", 1, nil, err
	}
	if len(before.Files) > maxExternalFiles {
		return "", 1, nil, fmt.Errorf("世界里有 %d 个文件，超过外部命令的记账上限 %d；先缩小工程，否则这次改动不会进链", len(before.Files), maxExternalFiles)
	}

	cmd := osexec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = filepath.Join(w.Root(), filepath.FromSlash(cwd))
	cmd.Env = childEnv(w, env)
	output, runErr := cmd.CombinedOutput()

	after, err := w.Capture()
	if err != nil {
		return string(output), 1, nil, err
	}
	pairs, err := w.MergeExternal(before, after)
	if err != nil {
		return string(output), 1, nil, err
	}

	if runErr != nil {
		var exitErr *osexec.ExitError
		if errors.As(runErr, &exitErr) {
			return string(output), exitErr.ExitCode(), pairs, nil
		}
		return string(output), 1, pairs, runErr
	}
	return string(output), 0, pairs, nil
}
