package codemode

import "reassay/bash"

func compileStages(userID string, script *bash.Script) ([]Stage, error) {
	if len(script.Atoms) == 0 {
		return nil, errNoCommands
	}
	stages := make([]Stage, 0, len(script.Atoms))
	for index, atom := range script.Atoms {
		stage, err := compileStage(userID, index, atom)
		if err != nil {
			return nil, err
		}
		stages = append(stages, stage)
	}
	return stages, nil
}

func compileStage(userID string, index int, atom bash.Atom) (Stage, error) {
	if err := validateAtom(atom); err != nil {
		return Stage{}, err
	}
	stage := Stage{
		Index: index + 1, Line: atom.Line, Source: atom.Text,
		Operator: atom.Op.String(), UserID: userID, Writes: atom.Write(),
	}
	for _, op := range atom.Effects() {
		stage.Effects = append(stage.Effects, Effect{Kind: op.Kind, Path: op.Path, Src: op.Src, Dst: op.Dst})
	}
	return stage, nil
}
