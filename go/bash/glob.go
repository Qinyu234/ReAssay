package bash

// 世界里的 glob：* 不跨 /，? 一个字符，** 跨目录。照 v1 的 glob_match。

import "strings"

// globMatch 判断路径是否匹配模式。
func globMatch(pattern, path string) bool {
	return matchFrom(strings.Split(pattern, "/"), strings.Split(path, "/"))
}

func matchFrom(pattern, path []string) bool {
	for len(pattern) > 0 {
		head := pattern[0]
		if head == "**" {
			// ** 吃掉零到多段。
			if len(pattern) == 1 {
				return true
			}
			for skip := 0; skip <= len(path); skip++ {
				if matchFrom(pattern[1:], path[skip:]) {
					return true
				}
			}
			return false
		}
		if len(path) == 0 || !segmentMatch(head, path[0]) {
			return false
		}
		pattern, path = pattern[1:], path[1:]
	}
	return len(path) == 0
}

func segmentMatch(pattern, segment string) bool {
	// 逐字符回溯，只支持 * 与 ?。
	var backPattern, backSegment int
	backPattern = -1
	p, s := 0, 0
	for s < len(segment) {
		if p < len(pattern) && (pattern[p] == '?' || pattern[p] == segment[s]) {
			p++
			s++
			continue
		}
		if p < len(pattern) && pattern[p] == '*' {
			backPattern, backSegment = p, s
			p++
			continue
		}
		if backPattern >= 0 {
			p = backPattern + 1
			backSegment++
			s = backSegment
			continue
		}
		return false
	}
	for p < len(pattern) && pattern[p] == '*' {
		p++
	}
	return p == len(pattern)
}
