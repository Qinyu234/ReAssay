package bash

// 原子执行：一个 Atom 要么是被拦截的指令，要么是白名单里的外部程序。
//
// cwd 是这次调用的视角（世界相对路径，空＝根）。它是**调用级**的：真 bash
// 工具每次调用都是新进程，cd 不带到下一次。cd 自己会返回新的视角。
//
// 入链不在这里做。同一次工具调用拆出来的几个原子要共用一个 group，所以
// 记账（顺序、分组、段号）归 FS manager。

import (
	"context"
	"fmt"

	"reassay/world"
)

// Run 执行一个原子，返回输出、退出码、要入链的指令对，以及这一步之后的视角。
func Run(ctx context.Context, w *world.World, atom Atom, cwd string) (string, int, []world.Pair, string, error) {
	if atom.Step != nil && atom.Step.kind == stepCd {
		next, err := changeDir(w, atom.Step.path, cwd)
		return "", 0, nil, next, err
	}
	if atom.External != nil {
		text, exit, pairs, err := runExternal(ctx, w, cwd, atom.External, atom.Env)
		return text, exit, pairs, cwd, err
	}
	out, pairs, err := exec(w, atom.Step, cwd)
	if err != nil {
		return out, 1, pairs, cwd, err
	}
	return out, 0, pairs, cwd, nil
}

// changeDir 算出新视角。cd 到不存在的地方按 bash 的规矩报错，视角不动。
func changeDir(w *world.World, path, cwd string) (string, error) {
	next, err := cdStep(cwd, path)
	if err != nil {
		return cwd, err
	}
	if next == "" {
		return "", nil
	}
	isDir, err := w.IsDir(next)
	if err != nil || !isDir {
		return cwd, fmt.Errorf("cd: %s: no such directory", path)
	}
	return next, nil
}
