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
	osexec "os/exec"
	"strings"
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

// externalArgs 判断一行是不是外部程序调用；是就返回 argv。
//
// 只认第一个词：`go test ./...` 可以，`go test && echo` 进不来（&& 在切词阶段
// 就被拒了），`./app` 也算。
func externalArgs(tokens []Token) ([]string, bool) {
	args, err := words(tokens)
	if err != nil {
		return nil, false
	}
	if len(args) == 0 {
		return nil, false
	}
	first := args[0]
	if defaultPrograms[first] {
		return args, true
	}
	if strings.HasPrefix(first, "./") && len(first) > 2 {
		return args, true
	}
	return nil, false
}

// runExternal 跑一个外部程序，并把它的改动补成指令对。
func (s *Shell) runExternal(ctx context.Context, line string, args []string) (string, int, error) {
	before, err := s.World.Capture()
	if err != nil {
		return "", 1, err
	}
	if len(before.Files) > maxExternalFiles {
		return "", 1, fmt.Errorf("世界里有 %d 个文件，超过外部命令的记账上限 %d；先缩小工程，否则这次改动不会进链", len(before.Files), maxExternalFiles)
	}

	cmd := osexec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = s.World.Root()
	output, runErr := cmd.CombinedOutput()

	after, err := s.World.Capture()
	if err != nil {
		return string(output), 1, err
	}
	pairs, err := s.World.MergeExternal(before, after)
	if err != nil {
		return string(output), 1, err
	}
	if len(pairs) > 0 && s.Chain != nil {
		record, err := s.Chain.Append(line, pairs)
		if err != nil {
			return string(output), 1, err
		}
		s.noteRecord(record)
	}

	if runErr != nil {
		var exitErr *osexec.ExitError
		if errors.As(runErr, &exitErr) {
			return string(output), exitErr.ExitCode(), nil
		}
		return string(output), 1, runErr
	}
	return string(output), 0, nil
}

