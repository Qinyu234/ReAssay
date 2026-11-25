package filesystem

import (
	"context"
	"time"

	"reassay/bash"
	"reassay/codemode"
)

func (m *Manager) Run(ctx context.Context, script, call string) Reply {
	program, err := codemode.Compile(m.mount.Owner, script)
	if err != nil {
		return Reply{Err: bash.HideHostRootWorld(m.world, err), Exit: 1}
	}
	return m.RunProgram(ctx, program, call)
}

func (m *Manager) RunProgram(ctx context.Context, program *codemode.Program, call string) Reply {
	start := time.Now()
	parsed, stages, err := m.prepareProgram(program)
	if err != nil {
		return failureReply(Reply{}, start, bash.HideHostRootWorld(m.world, err), 1)
	}
	if len(parsed.Atoms) == 0 {
		return Reply{Wall: time.Since(start)}
	}
	if programWrites(parsed.Atoms) {
		m.call.Lock()
		defer m.call.Unlock()
	}
	m.barrier()
	return m.executeProgram(ctx, parsed.Atoms, stages, program.UserID(), call, start)
}

func failureReply(reply Reply, start time.Time, err error, exit int) Reply {
	reply.Err = err
	reply.Exit = exit
	reply.Wall = time.Since(start)
	return reply
}
