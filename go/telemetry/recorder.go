package telemetry

import (
	"context"
	"fmt"
)

func (r *Recorder) Close() error {
	if r == nil || r.provider == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), closeTimeout)
	defer cancel()
	shutdownErr := r.provider.Shutdown(ctx)
	r.mu.Lock()
	file := r.file
	r.file = nil
	r.mu.Unlock()
	var closeErr error
	if file != nil {
		closeErr = file.Close()
	}
	if shutdownErr != nil {
		r.recordRemoteError(shutdownErr)
	}
	if closeErr != nil {
		return fmt.Errorf("telemetry: close trace file: %w", closeErr)
	}
	return nil
}

func (r *Recorder) Path() string {
	if r == nil {
		return ""
	}
	return r.path
}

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
