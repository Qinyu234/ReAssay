package fsops

// gateLog exposes the shared event log the fake gate and fake root write to. It exists
// so every ordering assertion reads the same log the fakes produced, instead of each
// test wiring its own pair and hoping they agree.
//
// A production Ops has no log; the field is nil and this returns an empty log, which
// makes the helper harmless if a future test forgets the fixture.
func (o *Ops) gateLog() *callLog {
	if o.log == nil {
		return &callLog{}
	}
	return o.log
}
