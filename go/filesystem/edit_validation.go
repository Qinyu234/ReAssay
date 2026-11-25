package filesystem

import (
	"fmt"
	"strings"
)

func (m *Manager) editCurrent(path, old string) (string, error) {
	current, err := m.world.Read(path)
	if err != nil {
		return "", err
	}
	count := strings.Count(current, old)
	switch {
	case count == 0:
		return "", fmt.Errorf("edit: old text not found in %s", path)
	case count > 1:
		return "", fmt.Errorf("edit: old text occurs %d times in %s; make it unique", count, path)
	}
	return current, nil
}
