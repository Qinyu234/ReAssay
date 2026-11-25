package world

import "strings"

func (c *cachedNames) lookup(name string) (exact bool, folded string) {
	if _, ok := c.exact[name]; ok {
		return true, name
	}
	if candidate, ok := c.folded[strings.ToLower(name)]; ok && strings.EqualFold(candidate, name) {
		return false, candidate
	}
	return false, ""
}

func (w *World) invalidateNames() {
	w.nameMu.Lock()
	clear(w.names)
	w.nameMu.Unlock()
}
