package agent

import (
	"context"
	"strings"
	"time"

	"reassay/filesystem"
)

type Executor interface {
	Run(ctx context.Context, command, call string) Result
}

type FS struct {
	Manager *filesystem.Manager
}

func (f FS) Run(ctx context.Context, command, call string) Result {
	reply := f.Manager.Run(ctx, command, call)
	res := truncate(reply.Output)
	res.Wall = reply.Wall
	res.ExitCode = reply.Exit
	res.Seq = reply.Seq
	res.Changed = reply.Changed
	res.Group = reply.Group
	res.Atoms = reply.Atoms
	res.Cwd = reply.Cwd
	res.Reads = reply.Reads
	if reply.Err != nil {
		if res.Output != "" && !strings.HasSuffix(res.Output, "\n") {
			res.Output += "\n"
		}
		res.Output += reply.Err.Error()
	}
	return res
}
