package telemetry

func (r *Recorder) RemoteEndpoint() string {
	if r == nil {
		return ""
	}
	return r.remoteEndpoint
}
func (r *Recorder) RemoteDisabled() string {
	if r == nil {
		return ""
	}
	return r.remoteDisabled
}
func (r *Recorder) LastError() string {
	if r == nil {
		return ""
	}
	r.errMu.Lock()
	defer r.errMu.Unlock()
	return r.lastError
}
func (r *Recorder) recordRemoteError(err error) {
	if r == nil || err == nil {
		return
	}
	r.errMu.Lock()
	defer r.errMu.Unlock()
	r.lastError = err.Error()
}
