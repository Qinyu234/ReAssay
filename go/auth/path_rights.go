package auth

import "fmt"

func (r Rights) AllowsRead(path string) error {
	if len(r.read) == 0 {
		return fmt.Errorf("read denied for %q: this session has no read rights", path)
	}
	segments, err := parsePath(path)
	if err != nil {
		return fmt.Errorf("read denied for %q: %v", path, err)
	}
	for _, pattern := range r.read {
		patternSegments, ok := parsePattern(pattern)
		if !ok {
			continue
		}
		if matchesPattern(segments, patternSegments) {
			return nil
		}
	}
	return fmt.Errorf("read denied for %q: does not match this session's read patterns %s", path, formatList(r.read))
}

func (r Rights) AllowsWrite(path string) error {
	if len(r.write) == 0 {
		return fmt.Errorf("write denied for %q: this session has no write rights", path)
	}
	if r.maxBytes == 0 {
		return fmt.Errorf("write denied for %q: this session's write budget is 0 (0 means no writes)", path)
	}
	if r.maxBytes < unlimitedBudget {
		return fmt.Errorf("write denied for %q: this session's write budget %d is invalid", path, r.maxBytes)
	}
	segments, err := parsePath(path)
	if err != nil {
		return fmt.Errorf("write denied for %q: %v", path, err)
	}
	for _, pattern := range r.write {
		patternSegments, ok := parsePattern(pattern)
		if !ok {
			continue
		}
		if matchesPattern(segments, patternSegments) {
			return nil
		}
	}
	return fmt.Errorf("write denied for %q: does not match this session's write patterns %s", path, formatList(r.write))
}
