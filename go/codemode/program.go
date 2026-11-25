package codemode

func (p *Program) UserID() string {
	if p == nil {
		return ""
	}
	return p.userID
}

func (p *Program) Source() string {
	if p == nil {
		return ""
	}
	return p.source
}

func (p *Program) Digest() string {
	if p == nil {
		return ""
	}
	return p.digest
}

func (p *Program) Stages() []Stage {
	if p == nil {
		return nil
	}
	out := make([]Stage, len(p.stages))
	copy(out, p.stages)
	for index := range out {
		out[index].Effects = append([]Effect(nil), p.stages[index].Effects...)
	}
	return out
}
