package auth

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func parsePattern(pattern string) ([]string, bool) {
	if pattern == "" || !utf8.ValidString(pattern) {
		return nil, false
	}
	if strings.HasPrefix(pattern, "/") || strings.HasSuffix(pattern, "/") {
		return nil, false
	}
	if strings.ContainsAny(pattern, `\:`) {
		return nil, false
	}
	if strings.IndexFunc(pattern, unicode.IsControl) >= 0 {
		return nil, false
	}
	segments := strings.Split(pattern, "/")
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return nil, false
		}
	}
	return segments, true
}

func parsePath(path string) ([]string, error) {
	if path == "" {
		return nil, fmt.Errorf("路径为空")
	}
	if !utf8.ValidString(path) {
		return nil, fmt.Errorf("不是合法的 UTF-8")
	}
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`) {
		return nil, fmt.Errorf("不是世界根相对路径")
	}
	if strings.HasSuffix(path, "/") {
		return nil, fmt.Errorf("带尾随斜杠，路径含义不确定")
	}
	if strings.ContainsAny(path, `\:`) {
		return nil, fmt.Errorf("含反斜杠或冒号（路径分隔/卷标/备用数据流），拒绝猜测")
	}
	if strings.IndexFunc(path, unicode.IsControl) >= 0 {
		return nil, fmt.Errorf("含控制字符")
	}
	segments := strings.Split(path, "/")
	for _, segment := range segments {
		switch segment {
		case "":
			return nil, fmt.Errorf("含空路径段")
		case ".":
			return nil, fmt.Errorf("含 . 路径段")
		case "..":
			return nil, fmt.Errorf("含 .. 路径段")
		}
	}
	return segments, nil
}

func matchSegment(pattern, segment string) bool {
	pat := []rune(pattern)
	seg := []rune(segment)

	patternIndex, segmentIndex := 0, 0
	star := -1
	starMatch := 0
	for segmentIndex < len(seg) {
		if patternIndex < len(pat) && pat[patternIndex] == '*' {
			star = patternIndex
			starMatch = segmentIndex
			patternIndex++
			continue
		}
		if patternIndex < len(pat) && pat[patternIndex] == seg[segmentIndex] {
			patternIndex++
			segmentIndex++
			continue
		}
		if star >= 0 {
			starMatch++
			segmentIndex = starMatch
			patternIndex = star + 1
			continue
		}
		return false
	}
	for patternIndex < len(pat) && pat[patternIndex] == '*' {
		patternIndex++
	}
	return patternIndex == len(pat)
}

func matchesPattern(segments, pattern []string) bool {
	type state struct{ patternIndex, segmentIndex int }
	memo := make(map[state]bool)

	var match func(patternIndex, segmentIndex int) bool
	match = func(patternIndex, segmentIndex int) bool {
		key := state{patternIndex, segmentIndex}
		if cached, ok := memo[key]; ok {
			return cached
		}
		var result bool
		switch {
		case patternIndex == len(pattern):
			result = segmentIndex == len(segments)
		case pattern[patternIndex] == "**":
			for next := segmentIndex + 1; next <= len(segments); next++ {
				if match(patternIndex+1, next) {
					result = true
					break
				}
			}
		case segmentIndex < len(segments):
			result = matchSegment(pattern[patternIndex], segments[segmentIndex]) &&
				match(patternIndex+1, segmentIndex+1)
		}
		memo[key] = result
		return result
	}
	return match(0, 0)
}

func patternCovers(parent, child []string) bool {
	type state struct{ parentIndex, childIndex int }
	memo := make(map[state]bool)

	var covers func(parentIndex, childIndex int) bool
	covers = func(parentIndex, childIndex int) bool {
		key := state{parentIndex, childIndex}
		if cached, ok := memo[key]; ok {
			return cached
		}
		var result bool
		switch {
		case parentIndex == len(parent):
			result = childIndex == len(child)
		case parent[parentIndex] == "**":
			for next := childIndex + 1; next <= len(child); next++ {
				if covers(parentIndex+1, next) {
					result = true
					break
				}
			}
		case childIndex < len(child) && child[childIndex] != "**":
			if matchSegment(parent[parentIndex], child[childIndex]) {
				result = covers(parentIndex+1, childIndex+1)
			}
		}
		memo[key] = result
		return result
	}
	return covers(0, 0)
}
