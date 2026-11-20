package agent

// FS 执行器：把模型的一步工具调用变成交给 FS manager 的一条事件。
//
// 这里不做解析、不做记账、不碰世界。它只负责把事件递过去、把回复接回来。

import (
	"context"
	"strings"

	"reassay/fsman"
)

// FS 是接 FS manager 的执行器。
type FS struct {
	Manager *fsman.Manager
}

// Run 把命令交给 FS manager。
//
// 出错时把错误接在已有输出后面：模型要看到「哪一段不认」，而不是一条空输出。
// 退出码照最后一段执行的结果。
func (f FS) Run(ctx context.Context, command string) Result {
	reply := f.Manager.Run(ctx, command)
	res := Truncate(reply.Output)
	res.Wall = reply.Wall
	res.ExitCode = reply.Exit
	res.Seq = reply.Seq
	res.Changed = reply.Changed
	res.Group = reply.Group
	res.Atoms = reply.Atoms
	res.Cwd = reply.Cwd
	if reply.Err != nil {
		if res.Output != "" && !strings.HasSuffix(res.Output, "\n") {
			res.Output += "\n"
		}
		res.Output += reply.Err.Error()
	}
	return res
}
