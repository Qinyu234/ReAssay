package fsops

func (o *Ops) gateLog() *callLog {
	if o.log == nil {
		return &callLog{}
	}
	return o.log
}
