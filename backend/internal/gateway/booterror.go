package gateway

import "errors"

// ErrBootConfig is the sentinel wrapped by every boot-time configuration failure
// (bad port, missing token, no logger). Boot failures are not contract errors — no
// request ever saw them — so they wrap a plain sentinel and stay distinguishable
// with errors.Is, rather than borrowing a wire code that clients would then have to
// treat as fatal.
var ErrBootConfig = errors.New("gateway: invalid boot configuration")

// wrapBootError wraps cause with the boot sentinel so errors.Is(err, ErrBootConfig)
// holds at the call site (cmd/reassayd) that decides whether to exit non-zero.
func wrapBootError(cause error) error {
	return errors.Join(ErrBootConfig, cause)
}
