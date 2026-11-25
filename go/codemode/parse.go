package codemode

import (
	"errors"
	"fmt"

	"reassay/bash"
)

func (p *Program) Parse() (*bash.Script, error) {
	if p == nil {
		return nil, errors.New("codemode: program is nil")
	}
	script, err := bash.ParseScript(p.source)
	if err != nil {
		return nil, fmt.Errorf("codemode: parse: %w", err)
	}
	if err := p.verify(script); err != nil {
		return nil, err
	}
	return script, nil
}

func (p *Program) verify(script *bash.Script) error {
	if err := verifyStages(p.stages, script); err != nil {
		return err
	}
	return verifyDigest(p)
}
