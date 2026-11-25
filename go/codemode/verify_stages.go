package codemode

import (
	"errors"
	"fmt"

	"reassay/bash"
)

func verifyStages(stages []Stage, script *bash.Script) error {
	if len(script.Atoms) != len(stages) {
		return errors.New("codemode: compiled stages are inconsistent")
	}
	for index, atom := range script.Atoms {
		if err := verifyStage(stages[index], atom); err != nil {
			return err
		}
	}
	return nil
}

func verifyStage(stage Stage, atom bash.Atom) error {
	if !sameText(stage, atom) || !sameControl(stage, atom) {
		return fmt.Errorf("codemode: stage %d is inconsistent", stage.Index)
	}
	return nil
}

func sameText(stage Stage, atom bash.Atom) bool {
	return atom.Text == stage.Source && atom.Line == stage.Line
}

func sameControl(stage Stage, atom bash.Atom) bool {
	return atom.Op.String() == stage.Operator && atom.Write() == stage.Writes
}
