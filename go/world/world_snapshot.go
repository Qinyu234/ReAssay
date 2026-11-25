package world

import "os"

func (w *World) snapshot() (map[string][]byte, error) {
	files, err := w.List()
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(files))
	for _, relative := range files {
		bytes, err := w.ReadBytes(relative)
		if err != nil {
			return nil, err
		}
		out[relative] = bytes
	}
	return out, nil
}

func copyFile(from, to string) error {
	bytes, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, bytes, 0o644)
}
