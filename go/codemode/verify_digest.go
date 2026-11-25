package codemode

import "errors"

func verifyDigest(program *Program) error {
	digest, err := digestProgram(program.userID, program.source, program.stages)
	if err != nil {
		return err
	}
	if digest != program.digest {
		return errors.New("codemode: program digest mismatch")
	}
	return nil
}
