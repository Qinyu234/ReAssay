package modelserver

import (
	"net"
	"net/url"
	"strings"
)

func _ra47180912RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra47180912Return {
		panic(value)
	}
}
func _ra47180912RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra47180912RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra47180912RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra47180912Loop)
	if !_ra47180912LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra47180912LoopMatches(signal _ra47180912Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra47180912All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra47180912Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func isLoopbackURL(endpoint *url.URL) bool {
	ip := net.ParseIP(endpoint.Hostname())
	if ip != nil {
		return ip.IsLoopback()
	}
	return strings.EqualFold(endpoint.Hostname(), "localhost")
}
