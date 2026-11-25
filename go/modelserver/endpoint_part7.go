package modelserver

import (
	"fmt"
	"net/url"
)

func _ra72589b8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func endpointError(target, endpoint *url.URL, err error) error {
	return wrapFail(errUpstream, err, fmt.Sprintf("redirect to %s is not allowed for %s", target, endpoint.Host))
}
