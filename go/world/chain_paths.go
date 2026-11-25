package world

func (r Record) Paths() []string {
	seen := make(map[string]bool)
	var out []string
	add := func(path string) {
		if path == "" || seen[path] {
			return
		}
		seen[path] = true
		out = append(out, path)
	}
	for _, pair := range r.Pairs {
		add(pair.Forward.Path)
		add(pair.Forward.Src)
		add(pair.Forward.Dst)
	}
	return out
}
