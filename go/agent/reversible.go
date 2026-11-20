package agent

// Reversible 把可逆 bash 接到 Executor 上：命令不进系统 shell，由 bash 包解析、
// 算逆元、改世界、入链。

import (
	"context"
	"strings"
	"time"

	"reassay/bash"
)

// Reversible 是可逆 bash 的执行器。
type Reversible struct {
	Shell *bash.Shell
}

// Run 执行一段脚本。
//
// 出错时把错误接在已有输出后面、退出码置 1：模型要看到「哪一行不认」，
// 而不是一条空输出。外部程序（cargo/go/git…）自己给退出码，照它的。
func (r Reversible) Run(ctx context.Context, command string) Result {
	start := time.Now()
	out, code, err := r.Shell.Run(ctx, command)
	res := Truncate(out)
	res.Wall = time.Since(start)
	res.ExitCode = code
	res.Seq = r.Shell.LastSeq
	res.Changed = r.Shell.LastChanged
	if err != nil {
		res.ExitCode = 1
		if res.Output != "" && !strings.HasSuffix(res.Output, "\n") {
			res.Output += "\n"
		}
		res.Output += err.Error()
	}
	return res
}
