package filesystem

import (
	"errors"
	"fmt"

	"reassay/bash"
	"reassay/codemode"
)

func (m *Manager) prepareProgram(program *codemode.Program) (*bash.Script, []codemode.Stage, error) {
	if program == nil {
		return nil, nil, errors.New("filesystem: compiled program is required")
	}
	if program.UserID() != m.mount.Owner {
		return nil, nil, fmt.Errorf("filesystem: program owner %q does not match mount owner %q", program.UserID(), m.mount.Owner)
	}
	parsed, err := program.Parse()
	if err != nil {
		return nil, nil, err
	}
	stages := program.Stages()
	if len(parsed.Atoms) != len(stages) {
		return nil, nil, errors.New("filesystem: compiled program provenance is inconsistent")
	}
	if len(parsed.Atoms) == 0 {
		return parsed, stages, nil
	}
	if len(parsed.Atoms) > maxAtoms {
		return nil, nil, fmt.Errorf("script splits into %d parts, exceeding the limit of %d; split it into multiple calls", len(parsed.Atoms), maxAtoms)
	}
	return parsed, stages, nil
}
