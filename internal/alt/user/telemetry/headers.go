package telemetry

import "strings"

func (r *Recorder) SetHeader(name, value string) bool {
	if r == nil || !validHeaderName(name) || strings.ContainsAny(value, "\r\n") {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return false
	}
	if r.headers == nil {
		r.headers = make(map[string]string)
	}
	r.headers[name] = value
	return true
}

func validHeaderName(name string) bool {
	if name == "" || strings.ContainsAny(name, ":\r\n ") {
		return false
	}
	switch strings.ToLower(name) {
	case "host", "content-length", "transfer-encoding", "connection", "upgrade":
		return false
	default:
		return true
	}
}
