package filesystem

import (
	"reassay/bash"
	"reassay/codemode"
)

func stageDetails(index int, stage codemode.Stage, userID string) (Atom, Provenance) {
	info := Atom{Stage: index + 1, Cmd: stage.Source}
	proof := Provenance{
		Stage: info.Stage, Source: stage.Source, Operator: stage.Operator,
		UserID: userID, Effects: stage.Effects,
	}
	return info, proof
}

func applyAtomResult(reply *Reply, info *Atom, proof *Provenance, result atomResult) {
	info.Exit, info.Seq, info.Changed = result.exit, result.seq, result.changed
	proof.Exit, proof.Seq = result.exit, result.seq
	if result.err != nil {
		info.Err = result.err.Error()
		proof.Err = info.Err
	}
	reply.Atoms = append(reply.Atoms, *info)
	reply.Provenance = append(reply.Provenance, *proof)
	reply.Seq = info.Seq
	reply.Changed = append(reply.Changed, info.Changed...)
	reply.Reads = append(reply.Reads, result.reads...)
	reply.Exit = result.exit
	reply.Err = result.err
	if result.err != nil && result.exit == 0 {
		reply.Exit = 1
	}
}
