package filesystem

import (
	"context"
	"strings"
	"time"

	"reassay/bash"
	"reassay/codemode"
	"reassay/world"
)

func (m *Manager) executeProgram(ctx context.Context, atoms []bash.Atom, stages []codemode.Stage, userID, call string, start time.Time) Reply {
	reply := Reply{Group: world.NewGroup(), Provenance: make([]Provenance, 0, len(atoms))}
	cwd := m.mount.Start()
	var out strings.Builder
	ok := true
	for index, atom := range atoms {
		if err := ctx.Err(); err != nil {
			return failureReply(reply, start, err, 1)
		}
		info, proof := stageDetails(index, stages[index], userID)
		if atom.Blocked() || shouldSkip(atom.Op, ok) {
			info.Skipped, proof.Skipped = true, true
			reply.Atoms = append(reply.Atoms, info)
			reply.Provenance = append(reply.Provenance, proof)
			continue
		}
		result := m.runAtom(ctx, atom, call, reply.Group, info.Stage, cwd, userID)
		result.err = bash.HideHostRootWorld(m.world, result.err)
		cwd = result.cwd
		out.WriteString(result.text)
		applyAtomResult(&reply, &info, &proof, result)
		ok = result.err == nil && result.exit == 0
	}
	reply.Output = out.String()
	reply.Cwd = cwd
	reply.Wall = time.Since(start)
	return reply
}

func shouldSkip(op bash.Op, ok bool) bool {
	switch op {
	case bash.OpAnd:
		return !ok
	case bash.OpOr:
		return ok
	}
	return false
}
